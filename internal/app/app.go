package app

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"tasktracker/internal/domain"
	"tasktracker/internal/service"
)

// App основной объект приложения
type App struct {
	service *service.SubjectService
	scanner *bufio.Scanner
}

// NewApp создает новое приложение
func NewApp(service *service.SubjectService) *App {
	return &App{
		service: service,
		scanner: bufio.NewScanner(os.Stdin),
	}
}

// Run запускает приложение
func (a *App) Run() error {
	fmt.Println("🚀 Запуск Task Tracker CLI")
	fmt.Println(strings.Repeat("=", 40))

	for {
		a.printMenu()

		fmt.Print("\nВыберите действие: ")
		if !a.scanner.Scan() {
			break
		}

		choice := strings.TrimSpace(a.scanner.Text())

		switch choice {
		case "1":
			a.addSubject()
		case "2":
			a.showAllSubjects()
		case "3":
			a.viewSubject()
		case "4":
			a.editSubject()
		case "5":
			a.deleteSubject()
		case "6":
			a.listBySemester()
		case "7":
			a.addTask()
		case "8":
			a.completeTask()
		case "9":
			a.updateDescription()
		case "0":
			fmt.Println("\n👋 Выход из программы...")
			return nil
		default:
			fmt.Println("❌ Неверный выбор")
		}

		fmt.Println()
	}
	return nil
}

// printMenu выводит главное меню
func (a *App) printMenu() {
	fmt.Println("\n" + strings.Repeat("=", 50))
	fmt.Println("              TASK TRACKER CLI")
	fmt.Println(strings.Repeat("=", 50))
	fmt.Println("1. 📝 Добавить предмет")
	fmt.Println("2. 📋 Показать все предметы")
	fmt.Println("3. 🔍 Просмотреть предмет")
	fmt.Println("4. ✏️  Редактировать предмет")
	fmt.Println("5. ❌ Удалить предмет")
	fmt.Println("6. 📅 Предметы по семестру")
	fmt.Println("7. ➕ Добавить задачу")
	fmt.Println("8. ✅ Отметить задачу выполненной")
	fmt.Println("9. 📝 Обновить описание предмета")
	fmt.Println("0. 🚪 Выход")
	fmt.Println(strings.Repeat("=", 50))
}

// getInput получает ввод от пользователя
func (a *App) getInput(prompt string) string {
	fmt.Print(prompt)
	a.scanner.Scan()
	return strings.TrimSpace(a.scanner.Text())
}

// getIntInput получает число от пользователя
func (a *App) getIntInput(prompt string) int {
	input := a.getInput(prompt)
	if num, err := strconv.Atoi(input); err == nil {
		return num
	}
	return 0
}

// getMultiLineInput получает многострочный ввод
func (a *App) getMultiLineInput(prompt string) string {
	fmt.Println(prompt)
	fmt.Println("(введите пустую строку для завершения):")

	var lines []string
	for {
		a.scanner.Scan()
		line := strings.TrimSpace(a.scanner.Text())
		if line == "" {
			break
		}
		lines = append(lines, line)
	}

	return strings.Join(lines, "\n")
}

// addSubject добавляет новый предмет
func (a *App) addSubject() {
	fmt.Println("\n" + strings.Repeat("=", 50))
	fmt.Println("            ДОБАВЛЕНИЕ ПРЕДМЕТА")
	fmt.Println(strings.Repeat("=", 50))

	// Получаем основную информацию
	name := a.getInput("Название предмета: ")
	if name == "" {
		fmt.Println("❌ Название не может быть пустым")
		return
	}

	semester := a.getIntInput("Семестр: ")
	year := a.getIntInput("Год: ")

	// Получаем описание
	fmt.Println("\n📋 Введите описание предмета (что в принципе надо сделать):")
	description := a.getMultiLineInput("")

	// Получаем задачи
	fmt.Println("\n📝 Введите конкретные задачи:")
	fmt.Println("(введите пустую строку для завершения)")
	var tasksList []string
	for i := 1; ; i++ {
		task := a.getInput(fmt.Sprintf("Задача %d: ", i))
		if task == "" {
			break
		}
		tasksList = append(tasksList, task)
	}

	// Получаем выполненные задачи
	fmt.Println("\n✅ Введите выполненные задачи:")
	fmt.Println("(введите пустую строку для завершения)")
	var completedList []string
	for i := 1; ; i++ {
		task := a.getInput(fmt.Sprintf("Выполненная задача %d: ", i))
		if task == "" {
			break
		}
		completedList = append(completedList, task)
	}

	// Получаем ссылку
	teacherLink := a.getInput("\n🔗 Ссылка на таблицу преподавателя (необязательно): ")

	// Создаем предмет
	subject, err := a.service.CreateSubject(name, semester, year, description, tasksList, completedList, teacherLink)
	if err != nil {
		fmt.Printf("❌ Ошибка: %v\n", err)
		return
	}

	fmt.Printf("\n✅ Предмет добавлен! ID: %s\n", subject.ID)
}

// showAllSubjects показывает все предметы в виде таблицы БЕЗ СОКРАЩЕНИЙ
func (a *App) showAllSubjects() {
	subjects, err := a.service.GetAllSubjects()
	if err != nil {
		fmt.Printf("❌ Ошибка: %v\n", err)
		return
	}

	if len(subjects) == 0 {
		fmt.Println("\n📭 Нет предметов")
		return
	}

	// ШАГ 1: Собираем все данные БЕЗ СОКРАЩЕНИЙ
	type rowData struct {
		id       string
		name     []string
		semester string
		year     string
		desc     []string
		tasks    []string
	}

	var rows []rowData

	for _, subject := range subjects {
		// Разбиваем название на строки если оно длинное
		nameLines := splitText(subject.Name, 25)

		// Очищаем описание и разбиваем на строки
		cleanDesc := cleanDescription(subject.Description)
		if cleanDesc == "" {
			cleanDesc = "-"
		}
		descLines := splitText(cleanDesc, 30)

		// Форматируем задачи БЕЗ СОКРАЩЕНИЙ
		tasksStr := formatTasksForTable(subject.Tasks, subject.Completed, 1000) // Большое число = без ограничений
		tasksLines := splitText(tasksStr, 40)

		// Находим максимальное количество строк для этого предмета
		maxLines := max(len(nameLines), len(descLines), len(tasksLines))

		// Создаем строки для этого предмета
		for i := 0; i < maxLines; i++ {
			row := rowData{}

			// Только на первой строке показываем ID, семестр и год
			if i == 0 {
				row.id = subject.ID
				row.semester = fmt.Sprintf("%d", subject.Semester)
				row.year = fmt.Sprintf("%d", subject.Year)
			} else {
				row.id = ""
				row.semester = ""
				row.year = ""
			}

			// Название
			if i < len(nameLines) {
				row.name = []string{nameLines[i]}
			} else {
				row.name = []string{""}
			}

			// Описание
			if i < len(descLines) {
				row.desc = []string{descLines[i]}
			} else {
				row.desc = []string{""}
			}

			// Задачи
			if i < len(tasksLines) {
				row.tasks = []string{tasksLines[i]}
			} else {
				row.tasks = []string{""}
			}

			rows = append(rows, row)
		}

		// Добавляем пустую строку-разделитель между предметами
		rows = append(rows, rowData{
			id:       "──",
			name:     []string{"────"},
			semester: "──",
			year:     "──",
			desc:     []string{"────"},
			tasks:    []string{"────"},
		})
	}

	// Убираем последний разделитель
	if len(rows) > 0 {
		rows = rows[:len(rows)-1]
	}

	// ШАГ 2: Рисуем таблицу
	colID := 5
	colName := 25
	colSem := 9
	colYear := 6
	colDesc := 30
	colTasks := 40

	totalWidth := colID + colName + colSem + colYear + colDesc + colTasks + 17

	fmt.Println()
	fmt.Println(strings.Repeat("─", totalWidth))

	title := "ТАБЛИЦА ПРЕДМЕТОВ"
	leftPadding := (totalWidth - len(title)) / 2
	rightPadding := totalWidth - len(title) - leftPadding
	fmt.Printf("%s%s%s\n",
		strings.Repeat(" ", leftPadding),
		title,
		strings.Repeat(" ", rightPadding))

	fmt.Println(strings.Repeat("─", totalWidth))

	// Шапка таблицы
	fmt.Printf("│ %-*s │ %-*s │ %-*s │ %-*s │ %-*s │ %-*s │\n",
		colID, "ID",
		colName, "НАЗВАНИЕ",
		colSem, "СЕМЕСТР",
		colYear, "ГОД",
		colDesc, "ОПИСАНИЕ",
		colTasks, "ЗАДАЧИ (✅/📝)")

	fmt.Println(strings.Repeat("─", totalWidth))

	// Данные БЕЗ СОКРАЩЕНИЙ
	for _, row := range rows {
		name := ""
		if len(row.name) > 0 {
			name = row.name[0]
		}

		desc := ""
		if len(row.desc) > 0 {
			desc = row.desc[0]
		}

		tasks := ""
		if len(row.tasks) > 0 {
			tasks = row.tasks[0]
		}

		// Если это разделитель
		if row.id == "──" {
			fmt.Printf("│ %-*s │ %-*s │ %-*s │ %-*s │ %-*s │ %-*s │\n",
				colID, "────",
				colName, "────────",
				colSem, "────",
				colYear, "────",
				colDesc, "────────",
				colTasks, "────────")
		} else {
			fmt.Printf("│ %-*s │ %-*s │ %-*s │ %-*s │ %-*s │ %-*s │\n",
				colID, row.id,
				colName, name,
				colSem, row.semester,
				colYear, row.year,
				colDesc, desc,
				colTasks, tasks)
		}
	}

	fmt.Println(strings.Repeat("─", totalWidth))
	fmt.Printf("Всего: %d предметов\n", len(subjects))
}

// splitText разбивает текст на строки заданной длины БЕЗ СОКРАЩЕНИЙ СЛОВ
func splitText(text string, maxLineLen int) []string {
	if text == "" {
		return []string{""}
	}

	// Если текст помещается в одну строку
	if len(text) <= maxLineLen {
		return []string{text}
	}

	var lines []string
	words := strings.Fields(text)

	for len(words) > 0 {
		line := ""
		// Собираем строку пока слова помещаются
		for len(words) > 0 {
			word := words[0]
			// Если это первое слово или слово помещается в строку
			if line == "" || len(line)+len(word)+1 <= maxLineLen {
				if line == "" {
					line = word
				} else {
					line += " " + word
				}
				words = words[1:]
			} else {
				break
			}
		}
		lines = append(lines, line)
	}

	return lines
}

// cleanDescription очищает описание
func cleanDescription(desc string) string {
	if desc == "" {
		return ""
	}

	// Заменяем переносы строк на запятые
	desc = strings.ReplaceAll(desc, "\r\n", ", ")
	desc = strings.ReplaceAll(desc, "\n", ", ")
	desc = strings.ReplaceAll(desc, "\r", ", ")

	// Убираем лишние пробелы
	return strings.TrimSpace(desc)
}

// formatTasksForTable форматирует задачи для таблицы БЕЗ СОКРАЩЕНИЙ
func formatTasksForTable(tasks []string, completed []string, maxWidth int) string {
	if len(tasks) == 0 && len(completed) == 0 {
		return "Нет задач"
	}

	var result []string

	// Выполненные задачи ВСЕ
	if len(completed) > 0 {
		for _, task := range completed {
			result = append(result, "✅ "+task)
		}
	}

	// Невыполненные задачи ВСЕ
	if len(tasks) > 0 {
		for _, task := range tasks {
			result = append(result, "📝 "+task)
		}
	}

	return strings.Join(result, ", ")
}

// viewSubject показывает детали одного предмета
func (a *App) viewSubject() {
	id := a.getInput("ID предмета: ")
	if id == "" {
		fmt.Println("❌ ID не может быть пустым")
		return
	}

	subject, err := a.service.GetSubjectByID(id)
	if err != nil {
		fmt.Printf("❌ Ошибка: %v\n", err)
		return
	}

	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Printf("               %s\n", subject.Name)
	fmt.Println(strings.Repeat("=", 80))

	fmt.Printf("ID: %s\n", subject.ID)
	fmt.Printf("Семестр: %d | Год: %d\n", subject.Semester, subject.Year)

	if subject.TeacherLink != "" {
		fmt.Printf("🔗 Ссылка на таблицу преподавателя: %s\n", subject.TeacherLink)
	}

	fmt.Println("\n📋 ОПИСАНИЕ:")
	if subject.Description == "" {
		fmt.Println("  Не указано")
	} else {
		lines := strings.Split(subject.Description, "\n")
		for _, line := range lines {
			fmt.Printf("  %s\n", line)
		}
	}

	fmt.Println("\n📝 ЗАДАЧИ:")
	if len(subject.Tasks) == 0 {
		fmt.Println("  Нет задач")
	} else {
		for i, task := range subject.Tasks {
			fmt.Printf("  %d. 📝 %s\n", i+1, task)
		}
	}

	fmt.Println("\n✅ ВЫПОЛНЕНО:")
	if len(subject.Completed) == 0 {
		fmt.Println("  Пока ничего")
	} else {
		for i, task := range subject.Completed {
			fmt.Printf("  %d. ✅ %s\n", i+1, task)
		}
	}

	progress := domain.CalculateProgress(*subject)
	fmt.Printf("\n📊 ПРОГРЕСС: %d%% (%d/%d задач)\n",
		progress.CompletionRate, progress.CompletedTasks, progress.TotalTasks)

	fmt.Printf("\n📅 Создан: %s\n", subject.CreatedAt.Format("02.01.2006 15:04"))
	fmt.Printf("📅 Обновлен: %s\n", subject.UpdatedAt.Format("02.01.2006 15:04"))
	fmt.Println(strings.Repeat("=", 80))
}

// editSubject редактирует предмет
func (a *App) editSubject() {
	id := a.getInput("ID предмета для редактирования: ")
	if id == "" {
		fmt.Println("❌ ID не может быть пустым")
		return
	}

	subject, err := a.service.GetSubjectByID(id)
	if err != nil {
		fmt.Printf("❌ Ошибка: %v\n", err)
		return
	}

	fmt.Println("\n" + strings.Repeat("=", 40))
	fmt.Println("     РЕДАКТИРОВАНИЕ ПРЕДМЕТА")
	fmt.Println(strings.Repeat("=", 40))

	fmt.Printf("Текущее название: %s\n", subject.Name)
	newName := a.getInput("Новое название (оставьте пустым чтобы не менять): ")
	if newName != "" {
		subject.Name = newName
	}

	fmt.Printf("Текущий семестр: %d\n", subject.Semester)
	if newSemester := a.getInput("Новый семестр (оставьте пустым чтобы не менять): "); newSemester != "" {
		if num, err := strconv.Atoi(newSemester); err == nil {
			subject.Semester = num
		}
	}

	fmt.Printf("Текущий год: %d\n", subject.Year)
	if newYear := a.getInput("Новый год (оставьте пустым чтобы не менять): "); newYear != "" {
		if num, err := strconv.Atoi(newYear); err == nil {
			subject.Year = num
		}
	}

	fmt.Printf("Текущая ссылка: %s\n", subject.TeacherLink)
	newLink := a.getInput("Новая ссылка (оставьте пустым чтобы не менять): ")
	if newLink != "" {
		subject.TeacherLink = newLink
	}

	// Сохраняем изменения
	if err := a.service.UpdateSubject(subject); err != nil {
		fmt.Printf("❌ Ошибка: %v\n", err)
		return
	}

	fmt.Println("\n✅ Предмет обновлен!")
}

// updateDescription обновляет описание предмета
func (a *App) updateDescription() {
	id := a.getInput("ID предмета: ")
	if id == "" {
		fmt.Println("❌ ID не может быть пустым")
		return
	}

	subject, err := a.service.GetSubjectByID(id)
	if err != nil {
		fmt.Printf("❌ Ошибка: %v\n", err)
		return
	}

	fmt.Println("\n" + strings.Repeat("=", 40))
	fmt.Println("    ОБНОВЛЕНИЕ ОПИСАНИЯ ПРЕДМЕТА")
	fmt.Println(strings.Repeat("=", 40))

	if subject.Description != "" {
		fmt.Println("Текущее описание:")
		fmt.Println(strings.Repeat("-", 40))
		fmt.Println(subject.Description)
		fmt.Println(strings.Repeat("-", 40))
	}

	fmt.Println("\nВведите новое описание:")
	newDescription := a.getMultiLineInput("")

	if err := a.service.UpdateDescription(id, newDescription); err != nil {
		fmt.Printf("❌ Ошибка: %v\n", err)
		return
	}

	fmt.Println("\n✅ Описание обновлено!")
}

// deleteSubject удаляет предмет
func (a *App) deleteSubject() {
	id := a.getInput("ID предмета для удаления: ")
	if id == "" {
		fmt.Println("❌ ID не может быть пустым")
		return
	}

	// Подтверждение
	subject, err := a.service.GetSubjectByID(id)
	if err != nil {
		fmt.Printf("❌ Ошибка: %v\n", err)
		return
	}

	fmt.Printf("\nВы действительно хотите удалить предмет?\n")
	fmt.Printf("ID: %s | Название: %s\n", subject.ID, subject.Name)

	confirm := a.getInput("Введите 'да' для подтверждения: ")
	if strings.ToLower(confirm) != "да" {
		fmt.Println("❌ Удаление отменено")
		return
	}

	if err := a.service.DeleteSubject(id); err != nil {
		fmt.Printf("❌ Ошибка: %v\n", err)
		return
	}

	fmt.Println("✅ Предмет удален!")
}

// listBySemester показывает предметы по семестру
func (a *App) listBySemester() {
	semester := a.getIntInput("Семестр: ")
	year := a.getIntInput("Год: ")

	subjects, err := a.service.GetSubjectsBySemester(semester, year)
	if err != nil {
		fmt.Printf("❌ Ошибка: %v\n", err)
		return
	}

	if len(subjects) == 0 {
		fmt.Printf("\n📭 Нет предметов в %d семестре %d года\n", semester, year)
		return
	}

	fmt.Printf("\n📅 Предметы %d семестра %d года:\n", semester, year)
	fmt.Println(strings.Repeat("=", 60))

	for _, subject := range subjects {
		fmt.Printf("\nID: %s | %s\n", subject.ID, subject.Name)
		fmt.Printf("  Задач: %d нужно сделать, %d сделано\n",
			len(subject.Tasks), len(subject.Completed))
		if subject.TeacherLink != "" {
			fmt.Printf("  Ссылка: %s\n", subject.TeacherLink)
		}
		fmt.Println()
	}
}

// addTask добавляет задачу в предмет
func (a *App) addTask() {
	id := a.getInput("ID предмета: ")
	if id == "" {
		fmt.Println("❌ ID не может быть пустым")
		return
	}

	task := a.getInput("Новая задача: ")
	if task == "" {
		fmt.Println("❌ Задача не может быть пустой")
		return
	}

	if err := a.service.AddTask(id, task); err != nil {
		fmt.Printf("❌ Ошибка: %v\n", err)
		return
	}

	fmt.Println("✅ Задача добавлена!")
}

// completeTask отмечает задачу как выполненную
func (a *App) completeTask() {
	id := a.getInput("ID предмета: ")
	if id == "" {
		fmt.Println("❌ ID не может быть пустым")
		return
	}

	// Показываем текущие задачи
	subject, err := a.service.GetSubjectByID(id)
	if err != nil {
		fmt.Printf("❌ Ошибка: %v\n", err)
		return
	}

	if len(subject.Tasks) == 0 {
		fmt.Println("📭 Нет задач для выполнения")
		return
	}

	fmt.Println("\n📝 Текущие задачи:")
	for i, task := range subject.Tasks {
		fmt.Printf("  %d. %s\n", i+1, task)
	}

	taskNum := a.getIntInput("\nНомер задачи для отметки выполненной: ")
	if taskNum < 1 || taskNum > len(subject.Tasks) {
		fmt.Println("❌ Неверный номер задачи")
		return
	}

	task := subject.Tasks[taskNum-1]
	if err := a.service.CompleteTask(id, task); err != nil {
		fmt.Printf("❌ Ошибка: %v\n", err)
		return
	}

	fmt.Println("✅ Задача отмечена как выполненная!")
}
