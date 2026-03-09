package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	_ "github.com/akemoon/crowdfunding-app-payment/docs"
)

const (
	envPostgresURL           = "POSTGRES_URL"
	envPostgresMigrationsDir = "POSTGRES_MIGRATIONS_DIR"

	envProjectSvcURL = "PROJECT_SVC_URL"

	envKafkaBrokers      = "KAFKA_BROKERS"
	envProjectTopic      = "PROJECT_TOPIC"
	envProjectGroupID    = "PROJECT_GROUP_ID"
	envContributionTopic = "CONTRIBUTION_TOPIC"
)

// @title Payment Service API
// @version 1.0
// @description Payment Service API for a Crowdfunding App.
func main() {
	mainCtx := context.Background()

	cfg, err := loadConfigFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	app := NewApp(mainCtx, cfg)

	err = app.Init()
	if err != nil {
		log.Fatalf("init app: %v", err)
	}

	err = app.Run()
	if err != nil {
		log.Fatalf("run app: %v", err)
	}
}

func getRequiredEnv(key string) (string, error) {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return "", fmt.Errorf("env %s is empty", key)
	}
	return val, nil
}

func parseBrokers(val string) []string {
	parts := strings.Split(val, ",")
	brokers := make([]string, 0, len(parts))
	for _, p := range parts {
		if b := strings.TrimSpace(p); b != "" {
			brokers = append(brokers, b)
		}
	}
	return brokers
}

func loadConfigFromEnv() (AppConfig, error) {
	postgresURL, err := getRequiredEnv(envPostgresURL)
	if err != nil {
		return AppConfig{}, err
	}

	migrationsDir, err := getRequiredEnv(envPostgresMigrationsDir)
	if err != nil {
		return AppConfig{}, err
	}

	projectSvcURL, err := getRequiredEnv(envProjectSvcURL)
	if err != nil {
		return AppConfig{}, err
	}

	kafkaBrokers, err := getRequiredEnv(envKafkaBrokers)
	if err != nil {
		return AppConfig{}, err
	}

	projectTopic, err := getRequiredEnv(envProjectTopic)
	if err != nil {
		return AppConfig{}, err
	}

	projectGroupID, err := getRequiredEnv(envProjectGroupID)
	if err != nil {
		return AppConfig{}, err
	}

	contributionTopic, err := getRequiredEnv(envContributionTopic)
	if err != nil {
		return AppConfig{}, err
	}

	return AppConfig{
		PostgresURL:           postgresURL,
		PostgresMigrationsDir: migrationsDir,
		ProjectSvcURL:         projectSvcURL,
		KafkaBrokers:          parseBrokers(kafkaBrokers),
		ProjectTopic:          projectTopic,
		ProjectGroupID:        projectGroupID,
		ContributionTopic:     contributionTopic,
	}, nil
}
