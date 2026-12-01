package main

import (
	"SPOTCIN/backend/internal/database"
	"SPOTCIN/backend/internal/routes"
	"SPOTCIN/backend/internal/services"
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	_ "github.com/joho/godotenv/autoload"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})))

	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		resp, err := http.Get("http://127.0.0.1:8080/health")
		if err != nil || resp.StatusCode != http.StatusOK {
			os.Exit(1)
		}
		os.Exit(0)
	}

	// importa a pasta local pro Garage e sai (serviço seed do compose)
	if len(os.Args) > 1 && os.Args[1] == "seed" {
		runSeed()
		return
	}

	// remove uma música do Garage e do catálogo: server remove "Nome.mp3"
	if len(os.Args) > 1 && os.Args[1] == "remove" {
		runRemove(os.Args[2:])
		return
	}

	db, err := database.Open()
	if err != nil {
		log.Fatalf("abrindo DB: %v", err)
	}

	if err := database.OpenRedis(); err != nil {
		log.Fatalf("abrindo Redis: %v", err)
	}

	if err := database.OpenGarage(); err != nil {
		log.Fatalf("abrindo Garage: %v", err)
	}

	go func() {
		err := database.WithAdvisoryLock(db, 1002, func() error {
			if err := services.SeedGarage(context.Background()); err != nil {
				slog.Error("seed_garage_failed", "err", err)
			}
			return services.ScanDatabase(db)
		})
		if err != nil {
			slog.Error("init_failed", "err", err)
		}
		slog.Info("init_done")

		// reescaneia de tempos em tempos pra pegar o que entrou ou saiu do bucket
		interval := scanInterval()
		if interval <= 0 {
			return
		}
		for range time.Tick(interval) {
			err := database.WithAdvisoryLock(db, 1002, func() error {
				return services.ScanDatabase(db)
			})
			if err != nil {
				slog.Error("rescan_failed", "err", err)
			}
		}
	}()

	addr := ":8080"
	log.Printf("Servidor rodando em http://localhost%s", addr)
	// o ListenAndServe cria um socket TCP que fica em listening na porta 8080 preparado pra receber conexões
	// os sockets são criados a cada novo cliente que se conecta
	if err := http.ListenAndServe(addr, routes.Setup(db)); err != nil {
		log.Fatal(err)
	}
}

// scanInterval lê SCAN_INTERVAL (ex: "30s", "5m"); "0" desliga o reescaneamento
func scanInterval() time.Duration {
	v := os.Getenv("SCAN_INTERVAL")
	if v == "" {
		return time.Minute
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		slog.Warn("SCAN_INTERVAL inválido, usando 1m", "value", v)
		return time.Minute
	}
	return d
}

// openGarageRetry tenta conectar no Garage por até ~1 min, já que ele pode subir depois
func openGarageRetry() error {
	var err error
	for i := 0; i < 30; i++ {
		if err = database.OpenGarage(); err == nil {
			return nil
		}
		time.Sleep(2 * time.Second)
	}
	return err
}

func runSeed() {
	if err := openGarageRetry(); err != nil {
		log.Fatalf("abrindo Garage: %v", err)
	}
	if err := services.SeedGarage(context.Background()); err != nil {
		log.Fatalf("seed: %v", err)
	}
}

func runRemove(args []string) {
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, `uso: server remove "Nome do arquivo.mp3"`)
		os.Exit(2)
	}
	db, err := database.Open()
	if err != nil {
		log.Fatalf("abrindo DB: %v", err)
	}
	if err := database.OpenGarage(); err != nil {
		log.Fatalf("abrindo Garage: %v", err)
	}
	err = database.WithAdvisoryLock(db, 1002, func() error {
		return services.RemoveSong(context.Background(), db, args[0])
	})
	if err != nil {
		log.Fatalf("remove: %v", err)
	}
	fmt.Printf("%s removida. Se ela ainda estiver em devseed/audio, apague de lá também, senão o seed sobe de novo.\n", args[0])
}
