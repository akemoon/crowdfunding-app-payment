package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"github.com/akemoon/crowdfunding-app-payment/api"
	projectClient "github.com/akemoon/crowdfunding-app-payment/client/project/resty"
	"github.com/akemoon/crowdfunding-app-payment/repo/payment/postgres"
	"github.com/akemoon/crowdfunding-app-payment/service/payment"
	pgLib "github.com/akemoon/golib/pglib"
)

const defaultHTTPAddr = ":80"

type AppConfig struct {
	PostgresDSN string
	HTTPPort    string
	ProjectURL  string
}

type App struct {
	ctx    context.Context
	config AppConfig

	pg *sql.DB

	paymentSvc *payment.Service
	server     *api.Server
}

func NewApp(ctx context.Context, config AppConfig) *App {
	return &App{ctx: ctx, config: config}
}

func (a *App) InitDB() error {
	var err error

	a.pg, err = pgLib.Connect(a.ctx, a.config.PostgresDSN)
	if err != nil {
		return fmt.Errorf("postgres connection: %w", err)
	}

	return nil
}

func (a *App) InitServices() {
	repo := postgres.NewPaymentRepo(a.pg)
	pClient := projectClient.NewProjectClient(a.config.ProjectURL)
	a.paymentSvc = payment.NewService(repo, pClient)
}

func (a *App) InitServer() {
	a.server = api.NewServer()
	a.server.AddPaymentHandlers(a.paymentSvc)
	a.server.AddSwaggerUI()
}

func (a *App) Init() error {
	err := a.InitDB()
	if err != nil {
		return fmt.Errorf("init db: %w", err)
	}

	a.InitServices()
	a.InitServer()

	return nil
}

func (a *App) Run() error {
	addr := ":" + a.config.HTTPPort
	if a.config.HTTPPort == "" {
		addr = defaultHTTPAddr
	}

	log.Printf("http server listening on %s", addr)

	err := a.server.ListenAndServe(addr)
	if err != nil {
		return fmt.Errorf("start server: %w", err)
	}

	return nil
}
