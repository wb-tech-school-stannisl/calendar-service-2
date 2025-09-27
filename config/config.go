package config

import "os"

type Config struct {
	DbDSN string
	Port  string
}

func Load() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "host=localhost user=postgres password=postgres dbname=calendar port=5432 sslmode=disable"
	}

	return &Config{
		DbDSN: dsn,
		Port:  port,
	}
}
