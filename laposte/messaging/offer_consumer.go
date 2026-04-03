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

func ConsumeOfferCreated(cfg config.RabbitMQConfig, subscriberService *service.SubscriberService) {
	for {
		if err := consumeOfferOnce(cfg, subscriberService); err != nil {
			log.Printf("RabbitMQ offer consumer error: %v", err)
			log.Printf("Retrying RabbitMQ offer consumer in 5s...")
			time.Sleep(5 * time.Second)
		}
	}
}

func consumeOfferOnce(cfg config.RabbitMQConfig, subscriberService *service.SubscriberService) error {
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

	if err := ch.ExchangeDeclare(cfg.Exchange, "topic", true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare exchange %s: %w", cfg.Exchange, err)
	}

	queue, err := ch.QueueDeclare(cfg.OfferQueue, true, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("declare queue %s: %w", cfg.OfferQueue, err)
	}

	if err := ch.QueueBind(queue.Name, cfg.OfferRoutingKey, cfg.Exchange, false, nil); err != nil {
		return fmt.Errorf("bind queue %s: %w", queue.Name, err)
	}

	messages, err := ch.Consume(queue.Name, "laposte-offer-created-consumer", false, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("consume queue %s: %w", queue.Name, err)
	}

	log.Printf("La Poste subscribed to offer.created exchange=%s routingKey=%s queue=%s", cfg.Exchange, cfg.OfferRoutingKey, queue.Name)

	for message := range messages {
		var event models.OfferCreatedEvent
		if err := json.Unmarshal(message.Body, &event); err != nil {
			log.Printf("Invalid offer.created payload: %v", err)
			_ = message.Nack(false, false)
			continue
		}

		if err := subscriberService.SendOfferAlerts(event); err != nil {
			log.Printf("Failed to process offer.created offerId=%s: %v", event.OfferID, err)
			_ = message.Nack(false, false)
			continue
		}

		if err := message.Ack(false); err != nil {
			log.Printf("Failed to ack offer.created offerId=%s: %v", event.OfferID, err)
		}
	}

	return fmt.Errorf("rabbitmq deliveries channel closed")
}
