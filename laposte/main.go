package main

import (
	"log"
	"net/http"
	"time"

	_ "github.com/lib/pq"

	"polymove/laposte/config"
	"polymove/laposte/db"
	"polymove/laposte/handler"
	"polymove/laposte/messaging"
	"polymove/laposte/repository"
	"polymove/laposte/service"
)

func main() {
	serverConfig := config.LoadServerConfig()
	dbConfig := config.LoadDatabaseConfig()
	rabbitConfig := config.LoadRabbitMQConfig()

	database, err := db.ConnectDatabase(dbConfig)
	if err != nil {
		log.Fatalf("db error: %v", err)
	}
	defer database.Close()

	subscriberRepo := repository.NewSubscriberRepository(database)
	subscriberService := service.NewSubscriberService(subscriberRepo)
	subscriberHandler := handler.NewSubscriberHandler(subscriberService)

	go messaging.ConsumeStudentRegistered(rabbitConfig, subscriberService)
	go messaging.ConsumeOfferCreated(rabbitConfig, subscriberService)

	mux := http.NewServeMux()
	subscriberHandler.RegisterRoutes(mux)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		w.WriteHeader(http.StatusOK)
	})

	srv := &http.Server{
		Addr:              ":" + serverConfig.Port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("laposte listening on :%s", serverConfig.Port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
