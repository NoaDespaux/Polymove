package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "polymove/mi8/pb"
)

// sampleNews is the list of news items this colporteur feeds into MI8.
var sampleNews = []*pb.News{
	{
		Id:      "col-1",
		Name:    "Paris to Host International AI Conference",
		Source:  "Tech Europe",
		Date:    "2026-02-19",
		Tags:    []string{"technology", "AI", "conference"},
		City:    "Paris",
		Country: "France",
	},
	{
		Id:      "col-2",
		Name:    "New High-Speed Rail Link Between Paris and Berlin",
		Source:  "European Transport News",
		Date:    "2026-02-18",
		Tags:    []string{"transport", "infrastructure", "Europe"},
		City:    "Paris",
		Country: "France",
	},
	{
		Id:      "col-3",
		Name:    "Berlin Tech Startup Raises €50M Series B",
		Source:  "Startup Insider",
		Date:    "2026-02-17",
		Tags:    []string{"startup", "funding", "technology"},
		City:    "Berlin",
		Country: "Germany",
	},
	{
		Id:      "col-4",
		Name:    "Tokyo Unveils New Smart City Initiative",
		Source:  "Asia Pacific Times",
		Date:    "2026-02-16",
		Tags:    []string{"smart-city", "technology", "innovation"},
		City:    "Tokyo",
		Country: "Japan",
	},
	{
		Id:      "col-5",
		Name:    "London Named Top European Finance Hub Again",
		Source:  "Financial World",
		Date:    "2026-02-15",
		Tags:    []string{"finance", "London", "Europe"},
		City:    "London",
		Country: "UK",
	},
	{
		Id:      "col-6",
		Name:    "Barcelona Smart Tourism Platform Launched",
		Source:  "Travel & Tech",
		Date:    "2026-02-14",
		Tags:    []string{"tourism", "technology", "smart-city"},
		City:    "Barcelona",
		Country: "Spain",
	},
}

func main() {
	addr := envOr("MI8_ADDRESS", "localhost:50051")

	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect to MI8 at %s: %v", addr, err)
	}
	defer conn.Close()

	client := pb.NewNewsServiceClient(conn)
	log.Printf("Colporteur connected to MI8 at %s — sending %d news items", addr, len(sampleNews))

	for _, news := range sampleNews {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		resp, err := client.CreateNews(ctx, &pb.CreateNewsRequest{News: news})
		cancel()

		if err != nil {
			log.Printf("  ✗ Failed to send '%s': %v", news.Name, err)
			continue
		}
		log.Printf("  ✓ Sent: [%s] %s (%s, %s)", resp.News.Id, resp.News.Name, resp.News.City, resp.News.Country)
	}

	fmt.Println("Colporteur done.")
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
