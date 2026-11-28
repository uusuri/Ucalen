package config

import (
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func SetupConnectionPoolConfig(url string) (*pgxpool.Config, error) {
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		log.Fatal("Config cannot be parsed")
		return nil, err
	}

	config.MinConns = 2
	config.MaxConns = 16
	config.MaxConnIdleTime = 30 * time.Minute
	config.MaxConnLifetime = time.Hour
	config.HealthCheckPeriod = time.Minute

	return config, err
}
