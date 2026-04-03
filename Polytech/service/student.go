package service

import (
	"fmt"
	"strings"
	"time"

	"polymove/polytech/models"
	"polymove/polytech/repository"
)

type StudentService struct {
	repo      *repository.StudentRepository
	publisher StudentRegisteredPublisher
}

type StudentRegisteredPublisher interface {
	PublishStudentRegistered(event models.StudentRegisteredEvent) error
}

func NewStudentService(repo *repository.StudentRepository, publisher StudentRegisteredPublisher) *StudentService {
	return &StudentService{repo: repo, publisher: publisher}
}

func (s *StudentService) CreateStudent(student *models.Student) error {
	if err := validateStudentFields(student); err != nil {
		return err
	}

	if err := s.repo.Create(student); err != nil {
		return err
	}

	if s.publisher != nil {
		event := models.StudentRegisteredEvent{
			StudentID: student.ID,
			Name:      strings.TrimSpace(student.Firstname + " " + student.Name),
			Domain:    student.Domain,
			CreatedAt: time.Now().UTC().Format(time.RFC3339),
		}
		if err := s.publisher.PublishStudentRegistered(event); err != nil {
			return fmt.Errorf("student created but event publish failed: %w", err)
		}
	}

	return nil
}

func (s *StudentService) GetStudentByID(id int64) (*models.Student, error) {
	return s.repo.GetByID(id)
}

func (s *StudentService) GetStudentsByDomain(domain string) ([]*models.Student, error) {
	if strings.TrimSpace(domain) == "" {
		return nil, ErrDomainRequired
	}
	return s.repo.GetByDomain(domain)
}

func (s *StudentService) UpdateStudent(id int64, update *models.StudentUpdate) (*models.Student, error) {
	return s.repo.Update(id, update)
}

func (s *StudentService) DeleteStudent(id int64) error {
	return s.repo.Delete(id)
}

func validateStudentFields(student *models.Student) error {
	if strings.TrimSpace(student.Firstname) == "" {
		return ErrFirstnameRequired
	}
	if strings.TrimSpace(student.Name) == "" {
		return ErrNameRequired
	}
	if strings.TrimSpace(student.Domain) == "" {
		return ErrDomainRequired
	}
	return nil
}
