package main

import (
	"log"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	"polymove/mi8/config"
	"polymove/mi8/db"
	"polymove/mi8/handler"
	"polymove/mi8/messaging"
	pb "polymove/mi8/pb"
	"polymove/mi8/repository"
	"polymove/mi8/service"
)

func main() {
	grpcConfig := config.LoadGRPCConfig()
	redisConfig := config.LoadRedisConfig()
	rabbitConfig := config.LoadRabbitMQConfig()

	redisClient, err := db.ConnectRedis(redisConfig)
	if err != nil {
		log.Fatalf("Redis connection error: %v", err)
	}
	defer redisClient.Close()
	log.Printf("Connected to Redis at %s:%s", redisConfig.Host, redisConfig.Port)

	newsRepo := repository.NewRedisNewsRepository(redisClient)
	cityScoreRepo := repository.NewRedisCityScoreRepository(redisClient)
	cityStatsRepo := repository.NewRedisCityStatsRepository(redisClient)
	newsService := service.NewNewsService(newsRepo, cityScoreRepo, cityStatsRepo)
	newsHandler := handler.NewNewsHandler(newsService)

	go messaging.ConsumeNewsCreated(rabbitConfig, newsService)
	go messaging.ConsumeOfferCreated(rabbitConfig, newsService)

	grpcServer := grpc.NewServer()

	pb.RegisterNewsServiceServer(grpcServer, newsHandler)

	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(grpcServer, healthServer)
	healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)

	reflection.Register(grpcServer)

	lis, err := net.Listen("tcp", ":"+grpcConfig.Port)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	log.Printf("MI8 gRPC server listening on :%s", grpcConfig.Port)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
