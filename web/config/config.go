package config

import (
	"fmt"
	"os"
)

type Config struct {
	PostgresDSN string
	RedisAddr   string
	FTPAddr     string
	FTPUser     string
	FTPPass     string
	ListenAddr  string
}

func Load() *Config {
	return &Config{
		PostgresDSN: fmt.Sprintf(
			"host=%s user=%s password=%s dbname=%s sslmode=disable",
			env("POSTGRES_HOST", "postgres"),
			env("POSTGRES_USER", "talentflow"),
			env("POSTGRES_PASSWORD", "talentflow"),
			env("POSTGRES_DB", "talentflow"),
		),
		RedisAddr:  env("REDIS_ADDR", "redis:6379"),
		FTPAddr:    env("FTP_ADDR", "ftp:21"),
		FTPUser:    env("FTP_USER", "ftpuser"),
		FTPPass:    env("FTP_PASS", "ftppass"),
		ListenAddr: env("LISTEN_ADDR", ":8080"),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
