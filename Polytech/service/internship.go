package service

import (
	"errors"
	"fmt"

	"polymove/polytech/client"
	"polymove/polytech/models"
	"polymove/polytech/repository"
)

type InternshipService struct {
	internshipRepo *repository.InternshipRepository
	studentRepo    *repository.StudentRepository
	erasmumuClient *client.ErasmumuClient
}

func NewInternshipService(
	internshipRepo *repository.InternshipRepository,
	studentRepo *repository.StudentRepository,
	erasmumuClient *client.ErasmumuClient,
) *InternshipService {
	return &InternshipService{
		internshipRepo: internshipRepo,
		studentRepo:    studentRepo,
		erasmumuClient: erasmumuClient,
	}
}

func (s *InternshipService) RegisterInternship(req *models.InternshipRequest) (*models.Internship, error) {
	offer, err := s.erasmumuClient.GetOffer(req.OfferID)
	if err != nil {
		if errors.Is(err, client.ErrOfferNotFound) {
			return nil, ErrOfferNotFound
		}
		return nil, fmt.Errorf("failed to retrieve offer: %w", err)
	}

	student, err := s.studentRepo.GetByID(req.StudentID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrStudentNotFound
		}
		return nil, fmt.Errorf("failed to retrieve student: %w", err)
	}

	internship := &models.Internship{
		StudentID: req.StudentID,
		OfferID:   req.OfferID,
	}

	if offer.Domain == student.Domain {
		internship.Status = "Approved"
		internship.Message = "Student successfully registered"
	} else {
		internship.Status = "Rejected"
		internship.Message = fmt.Sprintf("Domain mismatch: student domain is %s, offer requires %s", student.Domain, offer.Domain)
	}

	if err := s.internshipRepo.Create(internship); err != nil {
		return nil, fmt.Errorf("failed to create internship: %w", err)
	}

	return internship, nil
}

func (s *InternshipService) GetInternshipByID(id int64) (*models.Internship, error) {
	return s.internshipRepo.GetByID(id)
}

var (
	ErrOfferNotFound   = errors.New("offer not found")
	ErrStudentNotFound = errors.New("student not found")
)
