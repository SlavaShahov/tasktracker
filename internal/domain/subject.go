package domain

import "time"

// Subject - модель предмета
type Subject struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Semester    int       `json:"semester"`
	Year        int       `json:"year"`
	Description string    `json:"description"`            // что в принципе надо сделать
	Tasks       []string  `json:"tasks"`                  // конкретные задачи
	Completed   []string  `json:"completed"`              // выполненные задачи
	TeacherLink string    `json:"teacher_link,omitempty"` // ссылка на таблицу преподавателя
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// NewSubject создает новый предмет
func NewSubject(name string, semester, year int) *Subject {
	now := time.Now()
	return &Subject{
		ID:          "", // ID будет установлен в репозитории
		Name:        name,
		Semester:    semester,
		Year:        year,
		Description: "",
		Tasks:       []string{},
		Completed:   []string{},
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}
