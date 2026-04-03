package messaging

import (
	"encoding/json"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"

	"polymove/polytech/config"
	"polymove/polytech/models"
)

type StudentRegisteredPublisher struct {
	cfg config.RabbitMQConfig
}

func NewStudentRegisteredPublisher(cfg config.RabbitMQConfig) *StudentRegisteredPublisher {
	return &StudentRegisteredPublisher{cfg: cfg}
}

func (p *StudentRegisteredPublisher) PublishStudentRegistered(event models.StudentRegisteredEvent) error {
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
		return fmt.Errorf("marshal student.registered event: %w", err)
	}

	if err := ch.Publish(
		p.cfg.Exchange,
		p.cfg.StudentRoutingKey,
		false,
		false,
		amqp.Publishing{
			ContentType:  "application/json",
			Body:         payload,
			DeliveryMode: amqp.Persistent,
		},
	); err != nil {
		return fmt.Errorf("publish student.registered event: %w", err)
	}

	return nil
}
