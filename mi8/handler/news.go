package handler

import (
	"context"
	"log"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"polymove/mi8/models"
	pb "polymove/mi8/pb"
	"polymove/mi8/service"
)

type NewsHandler struct {
	pb.UnimplementedNewsServiceServer
	service *service.NewsService
}

func NewNewsHandler(service *service.NewsService) *NewsHandler {
	return &NewsHandler{service: service}
}

func (h *NewsHandler) GetLatestNews(ctx context.Context, req *pb.GetLatestNewsRequest) (*pb.GetLatestNewsResponse, error) {
	log.Printf("GetLatestNews called with limit: %d", req.Limit)

	news, err := h.service.GetLatestNews(int(req.Limit))
	if err != nil {
		log.Printf("Error getting latest news: %v", err)
		return nil, err
	}

	return &pb.GetLatestNewsResponse{News: convertToProtoNews(news)}, nil
}

func (h *NewsHandler) GetLatestNewsInCity(ctx context.Context, req *pb.GetLatestNewsInCityRequest) (*pb.GetLatestNewsInCityResponse, error) {
	log.Printf("GetLatestNewsInCity called with city: %s, limit: %d", req.City, req.Limit)

	news, err := h.service.GetLatestNewsByCity(req.City, int(req.Limit))
	if err != nil {
		log.Printf("Error getting latest news in city: %v", err)
		return nil, err
	}

	return &pb.GetLatestNewsInCityResponse{News: convertToProtoNews(news)}, nil
}

func (h *NewsHandler) CreateNews(ctx context.Context, req *pb.CreateNewsRequest) (*pb.CreateNewsResponse, error) {
	if req.News == nil {
		return nil, status.Error(codes.InvalidArgument, "news is required")
	}
	log.Printf("CreateNews called: %s (%s)", req.News.Name, req.News.City)

	news := &models.News{
		ID:      req.News.Id,
		Name:    req.News.Name,
		Source:  req.News.Source,
		Date:    req.News.Date,
		Tags:    req.News.Tags,
		City:    req.News.City,
		Country: req.News.Country,
	}

	if err := h.service.CreateNews(news); err != nil {
		log.Printf("Error creating news: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "invalid news: %v", err)
	}

	return &pb.CreateNewsResponse{News: req.News}, nil
}

func convertToProtoNews(news []models.News) []*pb.News {
	result := make([]*pb.News, len(news))
	for i, n := range news {
		result[i] = &pb.News{
			Id:      n.ID,
			Name:    n.Name,
			Source:  n.Source,
			Date:    n.Date,
			Tags:    n.Tags,
			City:    n.City,
			Country: n.Country,
		}
	}
	return result
}

func (h *NewsHandler) GetCityScore(ctx context.Context, req *pb.GetCityScoreRequest) (*pb.GetCityScoreResponse, error) {
	log.Printf("GetCityScore called for city: %s", req.City)

	cityScore, err := h.service.GetCityScore(req.City)
	if err != nil {
		log.Printf("Error getting city score for %s: %v", req.City, err)
		return nil, status.Errorf(codes.NotFound, "city score not found: %v", err)
	}

	return &pb.GetCityScoreResponse{CityScore: convertToProtoCityScore(cityScore)}, nil
}

func (h *NewsHandler) GetTopCities(ctx context.Context, req *pb.GetTopCitiesRequest) (*pb.GetTopCitiesResponse, error) {
	log.Printf("GetTopCities called with limit: %d", req.Limit)

	cities, err := h.service.GetTopCities(int(req.Limit))
	if err != nil {
		log.Printf("Error getting top cities: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to get top cities: %v", err)
	}

	result := make([]*pb.CityScore, len(cities))
	for i := range cities {
		result[i] = convertToProtoCityScore(&cities[i])
	}

	return &pb.GetTopCitiesResponse{Cities: result}, nil
}

func (h *NewsHandler) GetCityStats(ctx context.Context, req *pb.GetCityStatsRequest) (*pb.GetCityStatsResponse, error) {
	log.Printf("GetCityStats called for city: %s", req.City)

	stats, err := h.service.GetCityStats(req.City)
	if err != nil {
		log.Printf("Error getting city stats for %s: %v", req.City, err)
		return nil, status.Errorf(codes.NotFound, "city stats not found: %v", err)
	}

	offersByDomain := make(map[string]int32, len(stats.OffersByDomain))
	for domain, count := range stats.OffersByDomain {
		offersByDomain[domain] = int32(count)
	}

	return &pb.GetCityStatsResponse{CityStats: &pb.CityStats{
		City:           stats.City,
		TotalOffers:    int32(stats.TotalOffers),
		OffersByDomain: offersByDomain,
		LastOfferDate:  stats.LastOfferDate,
	}}, nil
}

func convertToProtoCityScore(cs *models.CityScore) *pb.CityScore {
	return &pb.CityScore{
		City:    cs.City,
		Country: cs.Country,
		Scores: &pb.Scores{
			QualityOfLife: int32(cs.Scores.QualityOfLife),
			Safety:        int32(cs.Scores.Safety),
			Economy:       int32(cs.Scores.Economy),
			Culture:       int32(cs.Scores.Culture),
		},
		LastUpdated: cs.LastUpdated,
	}
}
