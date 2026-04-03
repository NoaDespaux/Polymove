package config

type RabbitMQConfig struct {
	URL               string
	Exchange          string
	StudentRoutingKey string
	OfferRoutingKey   string
	OfferQueue        string
}

func LoadRabbitMQConfig() RabbitMQConfig {
	return RabbitMQConfig{
		URL:               EnvOr("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		Exchange:          EnvOr("EVENTS_EXCHANGE", "polymove.events"),
		StudentRoutingKey: EnvOr("STUDENT_ROUTING_KEY", "student.registered"),
		OfferRoutingKey:   EnvOr("OFFER_ROUTING_KEY", "offer.created"),
		OfferQueue:        EnvOr("OFFER_QUEUE", "polytech.offer.created"),
	}
}
