package messaging

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"polymove/laposte/config"
	"polymove/laposte/models"
	"polymove/laposte/service"
)

func ConsumeStudentRegistered(cfg config.RabbitMQConfig, subscriberService *service.SubscriberService) {
	for {
		if err := consumeOnce(cfg, subscriberService); err != nil {
			log.Printf("RabbitMQ consumer error: %v", err)
			log.Printf("Retrying RabbitMQ consumer in 5s...")
			time.Sleep(5 * time.Second)
		}
	}
}

func consumeOnce(cfg config.RabbitMQConfig, subscriberService *service.SubscriberService) error {
	conn, err := amqp.Dial(cfg.URL)
	if err != nil {
		return fmt.Errorf("dial rabbitmq: %w", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("open channel: %w", err)
	}
	defer ch.Close()

	if err := ch.ExchangeDeclare(
		cfg.Exchange,
		"topic",
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		return fmt.Errorf("declare exchange %s: %w", cfg.Exchange, err)
	}

	queue, err := ch.QueueDeclare(
		cfg.StudentQueue,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("declare queue %s: %w", cfg.StudentQueue, err)
	}

	if err := ch.QueueBind(queue.Name, cfg.StudentRoutingKey, cfg.Exchange, false, nil); err != nil {
		return fmt.Errorf("bind queue %s: %w", queue.Name, err)
	}

	messages, err := ch.Consume(
		queue.Name,
		"laposte-student-registered-consumer",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("consume queue %s: %w", queue.Name, err)
	}

	log.Printf("La Poste subscribed to RabbitMQ exchange=%s routingKey=%s queue=%s", cfg.Exchange, cfg.StudentRoutingKey, queue.Name)

	for message := range messages {
		var event models.StudentRegisteredEvent
		if err := json.Unmarshal(message.Body, &event); err != nil {
			log.Printf("Invalid student.registered payload: %v", err)
			_ = message.Nack(false, false)
			continue
		}

		if err := subscriberService.RegisterStudent(event); err != nil {
			log.Printf("Failed to process student.registered studentId=%d: %v", event.StudentID, err)
			_ = message.Nack(false, false)
			continue
		}

		if err := message.Ack(false); err != nil {
			log.Printf("Failed to ack message studentId=%d: %v", event.StudentID, err)
		}
	}

	return fmt.Errorf("rabbitmq deliveries channel closed")
}
