package config

type RabbitMQConfig struct {
	URL        string
	Exchange   string
	RoutingKey string
}

func LoadRabbitMQConfig() RabbitMQConfig {
	return RabbitMQConfig{
		URL:        EnvOr("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		Exchange:   EnvOr("EVENTS_EXCHANGE", "polymove.events"),
		RoutingKey: EnvOr("OFFER_ROUTING_KEY", "offer.created"),
	}
}
