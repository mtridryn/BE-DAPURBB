package config

import (
	"fmt"
	"os"
)

type DBConfig struct {
	DSN string
}

type Config struct {
	DB DBConfig
	// add JWTSecret, Midtrans keys etc
	MidtransServerKey string
	JWTSecret         string
}

func LoadConfig() *Config {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
			os.Getenv("DB_USER"),
			os.Getenv("DB_PASSWORD"),
			os.Getenv("DB_HOST"),
			os.Getenv("DB_PORT"),
			os.Getenv("DB_NAME"),
		)
	}

	return &Config{
		DB:                DBConfig{DSN: dsn},
		MidtransServerKey: os.Getenv("MIDTRANS_SERVER_KEY"),
		JWTSecret:         os.Getenv("JWT_SECRET"),
	}
}
