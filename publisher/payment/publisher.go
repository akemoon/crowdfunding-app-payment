package payment

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/akemoon/crowdfunding-app-payment/publisher/payment/contribution"
	"github.com/segmentio/kafka-go"
)

type Publisher struct {
	writer            *kafka.Writer
	contributionTopic string
}

func New(brokers []string, contributionTopic string) (*Publisher, error) {
	if len(brokers) == 0 {
		return nil, fmt.Errorf("empty kafka brokers")
	}
	if contributionTopic == "" {
		return nil, fmt.Errorf("empty contribution topic")
	}

	writer := &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Balancer:     &kafka.LeastBytes{},
		RequiredAcks: kafka.RequireAll,
	}

	return &Publisher{
		writer:            writer,
		contributionTopic: contributionTopic,
	}, nil
}

func (p *Publisher) PublishContribution(ctx context.Context, e contribution.Event) error {
	payload, err := json.Marshal(e)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}

	msg := kafka.Message{
		Topic: p.contributionTopic,
		Key:   []byte(e.ProjectID.String()),
		Value: payload,
	}

	return p.writer.WriteMessages(ctx, msg)
}

// TODO: func (p *Publisher) PublishPayout(ctx context.Context, e payout.Event) error

func (p *Publisher) Close() error {
	err := p.writer.Close()
	p.writer = nil
	return err
}
