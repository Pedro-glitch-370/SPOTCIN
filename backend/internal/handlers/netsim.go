package handlers

import (
	"context"
	"math/rand/v2"
	"net/http"
	"path/filepath"
	"strings"
	"time"
)

// Simulação de rede instável para demonstrar o buffer: a faixa alterna fases
// de rede boa, ruim e travada, com média (~36 KB/s) abaixo do bitrate (~40 KB/s)

const simSongFile = "One-Winged Angel.mp3"

// isSimulatedSong diz se a chave é a da faixa com rede simulada
func isSimulatedSong(key string) bool {
	return strings.EqualFold(filepath.Base(key), simSongFile)
}

// Faixa que sempre responde 404, para demonstrar o aviso de faixa indisponível
const unavailableSongFile = "Dance of Illusions.mp3"

// isUnavailableSim diz se a chave é a da faixa indisponível
func isUnavailableSim(key string) bool {
	return strings.EqualFold(filepath.Base(key), unavailableSongFile)
}

type netPhase struct {
	bytesPerSec int // 0 = travado
	minDur      time.Duration
	maxDur      time.Duration
}

var netPhases = []netPhase{
	{bytesPerSec: 160 * 1024, minDur: 2 * time.Second, maxDur: 4 * time.Second},
	{bytesPerSec: 16 * 1024, minDur: 4 * time.Second, maxDur: 8 * time.Second},
	{bytesPerSec: 0, minDur: 4 * time.Second, maxDur: 10 * time.Second},
}

const simChunk = 4 * 1024

// unstableWriter envia o corpo em fatias, na taxa da fase atual
type unstableWriter struct {
	http.ResponseWriter
	ctx      context.Context
	rc       *http.ResponseController
	phase    netPhase
	phaseEnd time.Time
}

// O início da faixa começa com rede boa para a reprodução conseguir iniciar;
// os seeks começam numa fase sorteada
func newUnstableWriter(w http.ResponseWriter, ctx context.Context, startGood bool) *unstableWriter {
	u := &unstableWriter{
		ResponseWriter: w,
		ctx:            ctx,
		rc:             http.NewResponseController(w),
	}
	if startGood {
		u.phase = netPhases[0]
		u.phaseEnd = time.Now().Add(netPhases[0].minDur)
	} else {
		u.nextPhase()
	}
	return u
}

// isStartRequest diz se a requisição pede a faixa desde o primeiro byte
func isStartRequest(r *http.Request) bool {
	rg := strings.TrimSpace(r.Header.Get("Range"))
	return rg == "" || strings.HasPrefix(rg, "bytes=0-")
}

func (u *unstableWriter) nextPhase() {
	u.phase = netPhases[rand.IntN(len(netPhases))]
	span := u.phase.maxDur - u.phase.minDur
	u.phaseEnd = time.Now().Add(u.phase.minDur + time.Duration(rand.Int64N(int64(span)+1)))
}

func (u *unstableWriter) sleep(d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-u.ctx.Done():
		return u.ctx.Err()
	}
}

func (u *unstableWriter) Write(p []byte) (int, error) {
	total := 0
	for len(p) > 0 {
		if time.Now().After(u.phaseEnd) {
			u.nextPhase()
		}
		// travado: espera a fase acabar sem enviar nada
		if u.phase.bytesPerSec == 0 {
			if err := u.sleep(time.Until(u.phaseEnd)); err != nil {
				return total, err
			}
			continue
		}

		n := min(simChunk, len(p))
		w, err := u.ResponseWriter.Write(p[:n])
		total += w
		if err != nil {
			return total, err
		}
		_ = u.rc.Flush() // manda a fatia já, senão o buffer do servidor mascara a taxa
		p = p[n:]

		delay := time.Duration(float64(n) / float64(u.phase.bytesPerSec) * float64(time.Second))
		if err := u.sleep(delay); err != nil {
			return total, err
		}
	}
	return total, nil
}
