package config

import (
	"os"
	"sipeka/pkg/db"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Config struct {
	Port string
	DB   *pgxpool.Pool
}

func Load() Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	return Config{
		Port: port,
		DB:   db.Connect(),
	}
}
