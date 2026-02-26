package client

import (
	"context"
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "polymove/mi8/pb"
)

type MI8Client struct {
	conn   *grpc.ClientConn
	client pb.NewsServiceClient
}

func NewMI8Client(address string) (*MI8Client, error) {
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MI8: %w", err)
	}
	return &MI8Client{
		conn:   conn,
		client: pb.NewNewsServiceClient(conn),
	}, nil
}

func (c *MI8Client) Close() error {
	return c.conn.Close()
}

func (c *MI8Client) GetLatestNews(ctx context.Context, limit int32) ([]*pb.News, error) {
	res, err := c.client.GetLatestNews(ctx, &pb.GetLatestNewsRequest{Limit: limit})
	if err != nil {
		return nil, fmt.Errorf("MI8 GetLatestNews: %w", err)
	}
	return res.News, nil
}

func (c *MI8Client) GetLatestNewsInCity(ctx context.Context, city string, limit int32) ([]*pb.News, error) {
	res, err := c.client.GetLatestNewsInCity(ctx, &pb.GetLatestNewsInCityRequest{City: city, Limit: limit})
	if err != nil {
		return nil, fmt.Errorf("MI8 GetLatestNewsInCity: %w", err)
	}
	return res.News, nil
}

func (c *MI8Client) CreateNews(ctx context.Context, news *pb.News) (*pb.News, error) {
	res, err := c.client.CreateNews(ctx, &pb.CreateNewsRequest{News: news})
	if err != nil {
		return nil, fmt.Errorf("MI8 CreateNews: %w", err)
	}
	return res.News, nil
}

func (c *MI8Client) GetCityScore(ctx context.Context, city string) (*pb.CityScore, error) {
	res, err := c.client.GetCityScore(ctx, &pb.GetCityScoreRequest{City: city})
	if err != nil {
		return nil, fmt.Errorf("MI8 GetCityScore: %w", err)
	}
	return res.CityScore, nil
}

func (c *MI8Client) GetTopCities(ctx context.Context, limit int32) ([]*pb.CityScore, error) {
	res, err := c.client.GetTopCities(ctx, &pb.GetTopCitiesRequest{Limit: limit})
	if err != nil {
		return nil, fmt.Errorf("MI8 GetTopCities: %w", err)
	}
	return res.Cities, nil
}
