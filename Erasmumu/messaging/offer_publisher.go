package messaging

import (
	"encoding/json"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"

	"polymove/erasmumu/config"
	"polymove/erasmumu/models"
)

type OfferCreatedPublisher struct {
	cfg config.RabbitMQConfig
}

func NewOfferCreatedPublisher(cfg config.RabbitMQConfig) *OfferCreatedPublisher {
	return &OfferCreatedPublisher{cfg: cfg}
}

func (p *OfferCreatedPublisher) PublishOfferCreated(event models.OfferCreatedEvent) error {
	conn, err := amqp.Dial(p.cfg.URL)
	if err != nil {
		return fmt.Errorf("connect rabbitmq: %w", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("open rabbitmq channel: %w", err)
	}
	defer ch.Close()

	if err := ch.ExchangeDeclare(
		p.cfg.Exchange,
		"topic",
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		return fmt.Errorf("declare exchange %s: %w", p.cfg.Exchange, err)
	}

	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal offer.created event: %w", err)
	}

	if err := ch.Publish(
		p.cfg.Exchange,
		p.cfg.RoutingKey,
		false,
		false,
		amqp.Publishing{
			ContentType:  "application/json",
			Body:         payload,
			DeliveryMode: amqp.Persistent,
		},
	); err != nil {
		return fmt.Errorf("publish offer.created event: %w", err)
	}

	return nil
}
