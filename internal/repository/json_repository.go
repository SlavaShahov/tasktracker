package repository

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"sync"
	"tasktracker/internal/domain"
)

// JSONRepository реализация репозитория для JSON файла
type JSONRepository struct {
	filePath string
	mu       sync.RWMutex
}

// NewJSONRepository создает новый репозиторий
func NewJSONRepository(filePath string) *JSONRepository {
	return &JSONRepository{
		filePath: filePath,
	}
}

// load загружает данные из файла
func (r *JSONRepository) load() ([]domain.Subject, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Если файла нет - возвращаем пустой список
	if _, err := os.Stat(r.filePath); os.IsNotExist(err) {
		return []domain.Subject{}, nil
	}

	data, err := os.ReadFile(r.filePath)
	if err != nil {
		return nil, fmt.Errorf("ошибка чтения файла: %v", err)
	}

	var subjects []domain.Subject
	if err := json.Unmarshal(data, &subjects); err != nil {
		return nil, fmt.Errorf("ошибка разбора JSON: %v", err)
	}

	return subjects, nil
}

// save сохраняет данные в файл
func (r *JSONRepository) save(subjects []domain.Subject) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	data, err := json.MarshalIndent(subjects, "", "  ")
	if err != nil {
		return fmt.Errorf("ошибка кодирования JSON: %v", err)
	}

	if err := os.WriteFile(r.filePath, data, 0644); err != nil {
		return fmt.Errorf("ошибка записи файла: %v", err)
	}

	return nil
}

// GetAll возвращает все предметы
func (r *JSONRepository) GetAll() ([]domain.Subject, error) {
	return r.load()
}

// GetByID возвращает предмет по ID
func (r *JSONRepository) GetByID(id string) (*domain.Subject, error) {
	subjects, err := r.load()
	if err != nil {
		return nil, err
	}

	for _, subject := range subjects {
		if subject.ID == id {
			return &subject, nil
		}
	}

	return nil, fmt.Errorf("предмет с ID %s не найден", id)
}

// Create создает новый предмет
func (r *JSONRepository) Create(subject *domain.Subject) error {
	subjects, err := r.load()
	if err != nil {
		return err
	}

	// Находим максимальный ID
	maxID := 0
	for _, s := range subjects {
		if id, err := strconv.Atoi(s.ID); err == nil && id > maxID {
			maxID = id
		}
	}

	// Устанавливаем следующий ID
	subject.ID = strconv.Itoa(maxID + 1)

	subjects = append(subjects, *subject)
	return r.save(subjects)
}

// Update обновляет предмет
func (r *JSONRepository) Update(updatedSubject *domain.Subject) error {
	subjects, err := r.load()
	if err != nil {
		return err
	}

	for i, subject := range subjects {
		if subject.ID == updatedSubject.ID {
			subjects[i] = *updatedSubject
			return r.save(subjects)
		}
	}

	return fmt.Errorf("предмет с ID %s не найден", updatedSubject.ID)
}

// Delete удаляет предмет
func (r *JSONRepository) Delete(id string) error {
	subjects, err := r.load()
	if err != nil {
		return err
	}

	for i, subject := range subjects {
		if subject.ID == id {
			subjects = append(subjects[:i], subjects[i+1:]...)
			return r.save(subjects)
		}
	}

	return fmt.Errorf("предмет с ID %s не найден", id)
}

// GetBySemester возвращает предметы по семестру
func (r *JSONRepository) GetBySemester(semester, year int) ([]domain.Subject, error) {
	subjects, err := r.load()
	if err != nil {
		return nil, err
	}

	var result []domain.Subject
	for _, subject := range subjects {
		if subject.Semester == semester && subject.Year == year {
			result = append(result, subject)
		}
	}

	return result, nil
}
