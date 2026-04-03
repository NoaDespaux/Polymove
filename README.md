# Polymove (Microservices in Go)

Polymove is a microservice-based platform that connects university students with international internship opportunities. This workspace contains multiple independent services, each with its own responsibility and database.

## Services
- **polytech**: student registry service backed by Postgres
- **Erasmumu**: internship offer service
- **MI8**: news and city score service backed by Redis (gRPC + RabbitMQ consumer)
- **Colporteur**: news publisher that emits `news.created` events to RabbitMQ
- **RabbitMQ**: message broker used for asynchronous event-driven communication

## Local development

### Requirements
- Go 1.22+
- Docker + Docker Compose

### Run with Docker Compose
```bash
cd /home/noa/Documents/DO4/microservices/Polymove
docker compose up --build
```
