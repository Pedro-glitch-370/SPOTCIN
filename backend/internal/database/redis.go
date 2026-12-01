package database

import (
	"context"
	"os"

	"github.com/redis/go-redis/v9"
)

var RDB *redis.Client

// abre a conexão com o Redis e faz um ping
func OpenRedis() error {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}
	RDB = redis.NewClient(&redis.Options{Addr: addr})
	return RDB.Ping(context.Background()).Err() // testa a conexão com ping
}