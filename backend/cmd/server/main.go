package main

import (
	"SPOTCIN/backend/internal/database"
	"SPOTCIN/backend/internal/routes"
	"SPOTCIN/backend/internal/services"
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"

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
	}()

	addr := ":8080"
	log.Printf("Servidor rodando em http://localhost%s", addr)
	// o ListenAndServe cria um socket TCP que fica em listening na porta 8080 preparado pra receber conexões
	// os sockets são criados a cada novo cliente que se conecta
	if err := http.ListenAndServe(addr, routes.Setup(db)); err != nil {
		log.Fatal(err)
	}
}