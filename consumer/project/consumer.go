package project

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"

	"github.com/akemoon/crowdfunding-app-payment/cluster/project"
	"github.com/akemoon/crowdfunding-app-payment/domain"
	"github.com/akemoon/crowdfunding-app-payment/service/payment"
	"github.com/segmentio/kafka-go"
)

type Consumer struct {
	reader *kafka.Reader
	svc    *payment.Service
}

func New(brokers []string, topic, groupID string, svc *payment.Service) *Consumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers: brokers,
		Topic:   topic,
		GroupID: groupID,
	})
	return &Consumer{reader: reader, svc: svc}
}

func (c *Consumer) Run(ctx context.Context) error {
	for {
		msg, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return nil
			}
			log.Printf("project consumer fetch: %v", err)
			continue
		}

		if err := c.handle(ctx, msg); err != nil {
			log.Printf("project consumer %v", err)
		}

		if err := c.reader.CommitMessages(ctx, msg); err != nil {
			log.Printf("project consumer commit: %v", err)
		}
	}
}

func (c *Consumer) Close() error {
	return c.reader.Close()
}

func (c *Consumer) handle(ctx context.Context, msg kafka.Message) error {
	var event project.Event
	err := json.Unmarshal(msg.Value, &event)
	if err != nil {
		return fmt.Errorf("project consumer unmarshal: %w", err)
	}

	if event.Type != project.EventTypeFinished {
		return nil
	}

	err = c.svc.Payout(ctx, event.EventID, event.Project.ID)
	if errors.Is(err, domain.ErrEventProcessed) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("payout: %w", err)
	}

	log.Printf("project consumer initiate payout for project %s", event.Project.ID)

	return nil
}
