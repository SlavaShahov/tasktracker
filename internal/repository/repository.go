package repository

import "tasktracker/internal/domain"

// SubjectRepository интерфейс для работы с предметами
type SubjectRepository interface {
	GetAll() ([]domain.Subject, error)
	GetByID(id string) (*domain.Subject, error)
	Create(subject *domain.Subject) error
	Update(subject *domain.Subject) error
	Delete(id string) error
	GetBySemester(semester, year int) ([]domain.Subject, error)
}
