package service

import (
	"strings"

	"polymove/polytech/models"
	"polymove/polytech/repository"
)

type StudentService struct {
	repo *repository.StudentRepository
}

func NewStudentService(repo *repository.StudentRepository) *StudentService {
	return &StudentService{repo: repo}
}

func (s *StudentService) CreateStudent(student *models.Student) error {
	if err := validateStudentFields(student); err != nil {
		return err
	}
	return s.repo.Create(student)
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
