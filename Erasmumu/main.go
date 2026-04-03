package main

import (
	"log"
	"net/http"
	"time"

	"polymove/erasmumu/config"
	"polymove/erasmumu/db"
	"polymove/erasmumu/handler"
	"polymove/erasmumu/messaging"
	"polymove/erasmumu/middleware"
	"polymove/erasmumu/repository"
	"polymove/erasmumu/service"
)

func main() {
	mongoConfig := config.LoadMongoConfig()
	serverConfig := config.LoadServerConfig()
	rabbitConfig := config.LoadRabbitMQConfig()

	client, collection, err := db.ConnectMongo(mongoConfig)
	if err != nil {
		log.Fatalf("mongo error: %v", err)
	}
	defer func() {
		_ = client.Disconnect(db.BackgroundContext())
	}()

	offerRepo := repository.NewOfferRepository(collection)
	offerPublisher := messaging.NewOfferCreatedPublisher(rabbitConfig)
	offerService := service.NewOfferService(offerRepo, offerPublisher)
	offerHandler := handler.NewOfferHandler(offerService)
	healthHandler := handler.NewHealthHandler()

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", healthHandler.HandleHealthz)
	offerHandler.RegisterRoutes(mux)

	srv := &http.Server{
		Addr:              ":" + serverConfig.Port,
		Handler:           middleware.Logging(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("erasmumu listening on :%s", serverConfig.Port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
