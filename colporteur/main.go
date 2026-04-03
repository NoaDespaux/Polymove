package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"

	amqp "github.com/rabbitmq/amqp091-go"
)

type newsInput struct {
	Id      string   `json:"id"`
	Name    string   `json:"name"`
	Source  string   `json:"source"`
	Date    string   `json:"date"`
	Tags    []string `json:"tags"`
	City    string   `json:"city"`
	Country string   `json:"country"`
}

func main() {
	brokerURL := envOr("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/")
	exchange := envOr("NEWS_EXCHANGE", "polymove.events")
	routingKey := envOr("NEWS_ROUTING_KEY", "news.created")

	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		log.Fatalf("Failed to read stdin: %v", err)
	}

	if len(data) == 0 {
		log.Print("No stdin payload provided. Exiting without publishing.")
		return
	}

	var items []newsInput
	if err := json.Unmarshal(data, &items); err != nil {
		log.Fatalf("Failed to parse news JSON: %v", err)
	}

	if len(items) == 0 {
		log.Fatal("No news items provided — pipe a JSON array to stdin")
	}

	conn, err := amqp.Dial(brokerURL)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ at %s: %v", brokerURL, err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Failed to open RabbitMQ channel: %v", err)
	}
	defer ch.Close()

	if err := ch.ExchangeDeclare(
		exchange,
		"topic",
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		log.Fatalf("Failed to declare exchange %s: %v", exchange, err)
	}

	log.Printf("Colporteur connected to RabbitMQ at %s and publishing %d events", brokerURL, len(items))

	for _, item := range items {
		payload, err := json.Marshal(item)
		if err != nil {
			log.Printf("  x Failed to encode event '%s': %v", item.Name, err)
			continue
		}

		err = ch.Publish(
			exchange,
			routingKey,
			false,
			false,
			amqp.Publishing{
				ContentType:  "application/json",
				Body:         payload,
				DeliveryMode: amqp.Persistent,
			},
		)
		if err != nil {
			log.Printf("  x Failed to publish '%s': %v", item.Name, err)
			continue
		}
		log.Printf("  + Published: [%s] %s (%s, %s)", item.Id, item.Name, item.City, item.Country)
	}

	fmt.Println("Colporteur done.")
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
