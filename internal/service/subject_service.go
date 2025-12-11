package service

import (
	"fmt"
	"tasktracker/internal/domain"
	"tasktracker/internal/repository"
	"time"
)

// SubjectService сервис для работы с предметами
type SubjectService struct {
	repo repository.SubjectRepository
}

// NewSubjectService создает новый сервис
func NewSubjectService(repo repository.SubjectRepository) *SubjectService {
	return &SubjectService{repo: repo}
}

// CreateSubject создает новый предмет
func (s *SubjectService) CreateSubject(name string, semester, year int, description string, tasks, completed []string, teacherLink string) (*domain.Subject, error) {
	if name == "" {
		return nil, fmt.Errorf("название не может быть пустым")
	}

	subject := domain.NewSubject(name, semester, year)
	subject.Description = description
	subject.Tasks = tasks
	subject.Completed = completed
	subject.TeacherLink = teacherLink

	if err := s.repo.Create(subject); err != nil {
		return nil, err
	}

	return subject, nil
}

// GetAllSubjects возвращает все предметы
func (s *SubjectService) GetAllSubjects() ([]domain.Subject, error) {
	return s.repo.GetAll()
}

// GetSubjectByID возвращает предмет по ID
func (s *SubjectService) GetSubjectByID(id string) (*domain.Subject, error) {
	return s.repo.GetByID(id)
}

// UpdateSubject обновляет предмет
func (s *SubjectService) UpdateSubject(subject *domain.Subject) error {
	subject.UpdatedAt = time.Now()
	return s.repo.Update(subject)
}

// DeleteSubject удаляет предмет
func (s *SubjectService) DeleteSubject(id string) error {
	return s.repo.Delete(id)
}

// GetSubjectsBySemester возвращает предметы по семестру
func (s *SubjectService) GetSubjectsBySemester(semester, year int) ([]domain.Subject, error) {
	return s.repo.GetBySemester(semester, year)
}

// AddTask добавляет задачу в список
func (s *SubjectService) AddTask(subjectID, task string) error {
	subject, err := s.repo.GetByID(subjectID)
	if err != nil {
		return err
	}

	subject.Tasks = append(subject.Tasks, task)
	subject.UpdatedAt = time.Now()

	return s.repo.Update(subject)
}

// CompleteTask отмечает задачу как выполненную
func (s *SubjectService) CompleteTask(subjectID, task string) error {
	subject, err := s.repo.GetByID(subjectID)
	if err != nil {
		return err
	}

	// Удаляем из Tasks и добавляем в Completed
	var newTasks []string
	found := false
	for _, t := range subject.Tasks {
		if t == task {
			found = true
			subject.Completed = append(subject.Completed, task)
		} else {
			newTasks = append(newTasks, t)
		}
	}

	if !found {
		return fmt.Errorf("задача '%s' не найдена в списке", task)
	}

	subject.Tasks = newTasks
	subject.UpdatedAt = time.Now()

	return s.repo.Update(subject)
}

// RemoveTask удаляет задачу из списка
func (s *SubjectService) RemoveTask(subjectID, task string) error {
	subject, err := s.repo.GetByID(subjectID)
	if err != nil {
		return err
	}

	var newTasks []string
	for _, t := range subject.Tasks {
		if t != task {
			newTasks = append(newTasks, t)
		}
	}

	subject.Tasks = newTasks
	subject.UpdatedAt = time.Now()

	return s.repo.Update(subject)
}

// RemoveCompleted удаляет задачу из списка "сделано"
func (s *SubjectService) RemoveCompleted(subjectID, task string) error {
	subject, err := s.repo.GetByID(subjectID)
	if err != nil {
		return err
	}

	var newCompleted []string
	for _, t := range subject.Completed {
		if t != task {
			newCompleted = append(newCompleted, t)
		}
	}

	subject.Completed = newCompleted
	subject.UpdatedAt = time.Now()

	return s.repo.Update(subject)
}

// UpdateDescription обновляет описание предмета
func (s *SubjectService) UpdateDescription(subjectID, description string) error {
	subject, err := s.repo.GetByID(subjectID)
	if err != nil {
		return err
	}

	subject.Description = description
	subject.UpdatedAt = time.Now()

	return s.repo.Update(subject)
}
