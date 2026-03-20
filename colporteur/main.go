package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "polymove/mi8/pb"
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
	addr := envOr("MI8_ADDRESS", "localhost:50051")

	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		log.Fatalf("Failed to read stdin: %v", err)
	}

	var items []newsInput
	if err := json.Unmarshal(data, &items); err != nil {
		log.Fatalf("Failed to parse news JSON: %v", err)
	}

	if len(items) == 0 {
		log.Fatal("No news items provided — pipe a JSON array to stdin")
	}

	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect to MI8 at %s: %v", addr, err)
	}
	defer conn.Close()

	client := pb.NewNewsServiceClient(conn)
	log.Printf("Colporteur connected to MI8 at %s — sending %d news items", addr, len(items))

	for _, item := range items {
		news := &pb.News{
			Id:      item.Id,
			Name:    item.Name,
			Source:  item.Source,
			Date:    item.Date,
			Tags:    item.Tags,
			City:    item.City,
			Country: item.Country,
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		resp, err := client.CreateNews(ctx, &pb.CreateNewsRequest{News: news})
		cancel()

		if err != nil {
			log.Printf("  ✗ Failed to send '%s': %v", item.Name, err)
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
