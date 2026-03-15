package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"github.com/akemoon/crowdfunding-app-payment/api"
	"github.com/akemoon/crowdfunding-app-payment/client/project/resty"
	"github.com/akemoon/crowdfunding-app-payment/consumer/project"
	"github.com/akemoon/crowdfunding-app-payment/metrics"
	paymentPublisher "github.com/akemoon/crowdfunding-app-payment/publisher/payment"
	"github.com/akemoon/crowdfunding-app-payment/repo/payment/postgres"
	"github.com/akemoon/crowdfunding-app-payment/service/payment"
	pgLib "github.com/akemoon/golib/postgres"
	"github.com/prometheus/client_golang/prometheus"
)

const (
	defaultHTTPAddr = ":80"
)

type AppConfig struct {
	PostgresURL           string
	PostgresMigrationsDir string

	ProjectSvcURL string

	KafkaBrokers      []string
	ProjectTopic      string
	ProjectGroupID    string
	ContributionTopic string
}

type App struct {
	ctx    context.Context
	config AppConfig

	pg *sql.DB

	paymentSvc      *payment.Service
	projectConsumer *project.Consumer
	publisher       *paymentPublisher.Publisher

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

func (a *App) InitServices() error {
	repo := postgres.NewPaymentRepo(a.pg)

	client := resty.NewProjectClient(a.config.ProjectSvcURL)

	var err error

	publisherMetrics := metrics.NewPublisherMetrics(prometheus.DefaultRegisterer)

	// TODO: maybe move to DBs
	a.publisher, err = paymentPublisher.New(a.config.KafkaBrokers, a.config.ContributionTopic, publisherMetrics)
	if err != nil {
		return fmt.Errorf("payment publisher: %w", err)
	}

	a.paymentSvc = payment.NewService(repo, client, a.publisher)
	a.projectConsumer = project.New(
		a.config.KafkaBrokers,
		a.config.ProjectTopic,
		a.config.ProjectGroupID,
		a.paymentSvc,
	)

	return nil
}

func (a *App) InitServer() {
	a.server = api.NewServer()
	a.server.AddPaymentHandlers(a.paymentSvc)
	a.server.AddMetrics()
}

func (a *App) Init() error {
	err := a.InitDB()
	if err != nil {
		return fmt.Errorf("init db: %w", err)
	}

	err = a.InitServices()
	if err != nil {
		return fmt.Errorf("init services: %w", err)
	}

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
