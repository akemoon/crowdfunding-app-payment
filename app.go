package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"github.com/akemoon/crowdfunding-app-payment/api"
	"github.com/akemoon/crowdfunding-app-payment/cluster/project/resty"
	"github.com/akemoon/crowdfunding-app-payment/consumer/project"
	"github.com/akemoon/crowdfunding-app-payment/repo/payment/postgres"
	"github.com/akemoon/crowdfunding-app-payment/service/payment"
	pgLib "github.com/akemoon/golib/postgres"
)

const (
	defaultHTTPAddr = ":80"
)

type AppConfig struct {
	PostgresURL           string
	PostgresMigrationsDir string

	ProjectSvcURL string

	KafkaBrokers   []string
	ProjectTopic   string
	ProjectGroupID string
}

type App struct {
	ctx    context.Context
	config AppConfig

	pg *sql.DB

	paymentSvc      *payment.Service
	projectConsumer *project.Consumer

	server *api.Server

	// TODO: atomic config loaded, app running
}

func NewApp(ctx context.Context, config AppConfig) *App {
	return &App{
		ctx:    ctx,
		config: config,
	}
}

func (a *App) InitDB() error {
	var err error

	a.pg, err = pgLib.Connect(a.ctx, a.config.PostgresURL)
	if err != nil {
		return fmt.Errorf("postgres connection: %w", err)
	}

	err = pgLib.Migrate(a.ctx, a.pg, a.config.PostgresMigrationsDir)
	if err != nil {
		return fmt.Errorf("postgres migration: %w", err)
	}

	return nil
}

func (a *App) InitServices() {
	repo := postgres.NewPaymentRepo(a.pg)

	client := resty.NewProjectClient(a.config.ProjectSvcURL)

	a.paymentSvc = payment.NewService(repo, client)
	a.projectConsumer = project.New(
		a.config.KafkaBrokers,
		a.config.ProjectTopic,
		a.config.ProjectGroupID,
		a.paymentSvc,
	)
}

func (a *App) InitServer() {
	a.server = api.NewServer()
	a.server.AddPaymentHandlers(a.paymentSvc)
	a.server.AddSwaggerUI()
	a.server.AddMetrics()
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
	log.Printf("start project consumer")
	go func() {
		err := a.projectConsumer.Run(a.ctx)
		if err != nil {
			log.Printf("project consumer: %v", err)
		}
	}()

	log.Printf("http server listening on %s", defaultHTTPAddr)

	err := a.server.ListenAndServe(defaultHTTPAddr)
	if err != nil {
		return fmt.Errorf("start server: %w", err)
	}

	return nil
}
