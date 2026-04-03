package main

import (
	"log"
	"net/http"
	"time"

	_ "github.com/lib/pq"

	"polymove/polytech/client"
	"polymove/polytech/config"
	"polymove/polytech/db"
	"polymove/polytech/handler"
	"polymove/polytech/messaging"
	"polymove/polytech/middleware"
	"polymove/polytech/repository"
	"polymove/polytech/service"
)

func main() {
	dbConfig := config.LoadDatabaseConfig()
	serverConfig := config.LoadServerConfig()
	erasmumuConfig := config.LoadErasmumuConfig()
	mi8Config := config.LoadMI8Config()
	rabbitConfig := config.LoadRabbitMQConfig()

	database, err := db.ConnectDatabase(dbConfig)
	if err != nil {
		log.Fatalf("db error: %v", err)
	}
	defer database.Close()

	mi8Client, err := client.NewMI8Client(mi8Config.Address)
	if err != nil {
		log.Fatalf("mi8 client error: %v", err)
	}
	defer mi8Client.Close()

	studentRepo := repository.NewStudentRepository(database)
	internshipRepo := repository.NewInternshipRepository(database)
	notificationRepo := repository.NewNotificationRepository(database)

	erasmumuClient := client.NewErasmumuClient(erasmumuConfig.BaseURL)
	studentPublisher := messaging.NewStudentRegisteredPublisher(rabbitConfig)

	studentService := service.NewStudentService(studentRepo, studentPublisher)
	internshipService := service.NewInternshipService(internshipRepo, studentRepo, erasmumuClient)
	notificationService := service.NewNotificationService(notificationRepo, studentRepo)

	studentHandler := handler.NewStudentHandler(studentService)
	notificationHandler := handler.NewNotificationHandler(notificationService)
	internshipHandler := handler.NewInternshipHandler(internshipService)
	newsHandler := handler.NewNewsHandler(mi8Client)
	cityScoreHandler := handler.NewCityScoreHandler(mi8Client)
	aggregatedOffersHandler := handler.NewAggregatedOffersHandler(erasmumuClient, mi8Client)
	recommendedOffersHandler := handler.NewRecommendedOffersHandler(studentService, notificationService, erasmumuClient, mi8Client)
	healthHandler := handler.NewHealthHandler()

	go messaging.ConsumeOfferCreated(rabbitConfig, notificationService)

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", healthHandler.HandleHealthz)
	studentHandler.RegisterRoutes(mux)
	notificationHandler.RegisterRoutes(mux)
	internshipHandler.RegisterRoutes(mux)
	newsHandler.RegisterRoutes(mux)
	cityScoreHandler.RegisterRoutes(mux)
	aggregatedOffersHandler.RegisterRoutes(mux)
	recommendedOffersHandler.RegisterRoutes(mux)

	srv := &http.Server{
		Addr:              ":" + serverConfig.Port,
		Handler:           middleware.Logging(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("polytech listening on :%s", serverConfig.Port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
