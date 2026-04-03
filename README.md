# Polymove (Microservices in Go)

Polymove is a microservice-based platform that connects university students with international internship opportunities. This workspace contains multiple independent services, each with its own responsibility and database.

## Local development

### Requirements
- Go 1.22+
- Docker + Docker Compose

### Run with Docker Compose
```bash
cd /home/noa/Documents/DO4/microservices/Polymove
docker compose up --build
```

### Seed demo data
To seed the database with mock data, run:
```bash
./seed.sh
```

### Start the Frontend
The frontend is available on http://localhost:3000