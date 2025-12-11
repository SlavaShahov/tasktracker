package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"tasktracker/internal/app"
	"tasktracker/internal/repository"
	"tasktracker/internal/service"
)

func main() {
	// Определяем путь к файлу данных
	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Fatal("Ошибка получения домашней директории:", err)
	}

	// Создаем директорию .tasktracker
	dataDir := filepath.Join(homeDir, ".tasktracker")
	fmt.Printf("Создаем директорию: %s\n", dataDir)

	if err := os.MkdirAll(dataDir, 0755); err != nil {
		log.Fatal("Ошибка создания директории:", err)
	}

	// Путь к файлу данных
	jsonFilePath := filepath.Join(dataDir, "subjects.json")
	fmt.Printf("Файл данных: %s\n", jsonFilePath)

	// Инициализация зависимостей
	repo := repository.NewJSONRepository(jsonFilePath)
	subjectService := service.NewSubjectService(repo)
	cliApp := app.NewApp(subjectService)

	// Запуск приложения
	if err := cliApp.Run(); err != nil {
		log.Fatal("Ошибка запуска:", err)
	}
}
