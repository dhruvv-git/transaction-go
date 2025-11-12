package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"

	"github.com/user/internal-transfers/pkg/application/httpserver"
	"github.com/user/internal-transfers/pkg/infrastructure/postgres"
	"github.com/user/internal-transfers/pkg/service"
)

const envFile = ".env"

func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags)
	loadEnv()
	cfg := loadConfig(logger)

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName, cfg.SSLMode)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		logger.Fatalf("connect to db: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		logger.Fatalf("ping db: %v", err)
	}

	repo := postgres.NewAccountRepository(db)
	usecase := service.NewAccountService(repo, logger)
	router := httpserver.NewRouter(usecase, logger)

	logger.Printf("listening on %s", cfg.ServerAddr)
	if err := router.Run(cfg.ServerAddr); err != nil {
		logger.Fatalf("server: %v", err)
	}
}

type config struct {
	ServerAddr string
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	SSLMode    string
}

func loadConfig(logger *log.Logger) config {
	return config{
		ServerAddr: requireEnv(logger, "SERVER_ADDR"),
		DBHost:     requireEnv(logger, "DB_HOST"),
		DBPort:     requireEnv(logger, "DB_PORT"),
		DBUser:     requireEnv(logger, "DB_USER"),
		DBPassword: requireEnv(logger, "DB_PASSWORD"),
		DBName:     requireEnv(logger, "DB_NAME"),
		SSLMode:    requireEnv(logger, "DB_SSLMODE"),
	}
}

func requireEnv(logger *log.Logger, key string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	logger.Fatalf("required env %s is missing", key)
	return ""
}

func loadEnv() {
	_ = godotenv.Load(envFile)
}
