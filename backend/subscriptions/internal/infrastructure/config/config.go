package config

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

func SetupConnectionPoolConfig(url string) (*pgxpool.Config, error) {
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, err
	}

	return config, err
}
