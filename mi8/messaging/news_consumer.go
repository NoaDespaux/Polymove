package messaging

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"polymove/mi8/config"
	"polymove/mi8/models"
	"polymove/mi8/service"
)

func ConsumeNewsCreated(cfg config.RabbitMQConfig, newsService *service.NewsService) {
	for {
		if err := consumeOnce(cfg, newsService); err != nil {
			log.Printf("RabbitMQ consumer error: %v", err)
			log.Printf("Retrying RabbitMQ consumer in 5s...")
			time.Sleep(5 * time.Second)
		}
	}
}

func consumeOnce(cfg config.RabbitMQConfig, newsService *service.NewsService) error {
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
		cfg.NewsQueue,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("declare queue %s: %w", cfg.NewsQueue, err)
	}

	if err := ch.QueueBind(queue.Name, cfg.NewsRoutingKey, cfg.Exchange, false, nil); err != nil {
		return fmt.Errorf("bind queue %s: %w", queue.Name, err)
	}

	messages, err := ch.Consume(
		queue.Name,
		"mi8-news-created-consumer",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("consume queue %s: %w", queue.Name, err)
	}

	log.Printf("MI8 subscribed to RabbitMQ exchange=%s routingKey=%s queue=%s", cfg.Exchange, cfg.NewsRoutingKey, queue.Name)

	for message := range messages {
		var news models.News
		if err := json.Unmarshal(message.Body, &news); err != nil {
			log.Printf("Invalid news.created payload: %v", err)
			_ = message.Nack(false, false)
			continue
		}

		if err := newsService.CreateNews(&news); err != nil {
			log.Printf("Failed to process news.created id=%s city=%s: %v", news.ID, news.City, err)
			_ = message.Nack(false, false)
			continue
		}

		if err := message.Ack(false); err != nil {
			log.Printf("Failed to ack message for news id=%s: %v", news.ID, err)
		}
	}

	return fmt.Errorf("rabbitmq deliveries channel closed")
}
