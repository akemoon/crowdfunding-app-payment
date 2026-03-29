package main

import (
	"context"
	"log"
	"os"
	"strings"

	_ "github.com/akemoon/crowdfunding-app-payment/docs"
)

const (
	envPostgresDSN = "POSTGRES_DSN"
	envHTTPPort    = "HTTP_PORT"
)

// @title           Contributions API
// @version         1.0
// @description     Payment service API for a Crowdfunding App (db-course variant).
// @BasePath        /
func main() {
	ctx := context.Background()

	dsn := strings.TrimSpace(os.Getenv(envPostgresDSN))
	if dsn == "" {
		log.Fatalf("env %s is empty", envPostgresDSN)
	}

	httpPort := strings.TrimSpace(os.Getenv(envHTTPPort))

	app := NewApp(ctx, AppConfig{
		PostgresDSN: dsn,
		HTTPPort:    httpPort,
	})

	err := app.Init()
	if err != nil {
		log.Fatalf("init app: %v", err)
	}

	err = app.Run()
	if err != nil {
		log.Fatalf("run app: %v", err)
	}
}
