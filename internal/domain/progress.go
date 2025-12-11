package domain

// ProgressInfo - информация о прогрессе
type ProgressInfo struct {
	TotalTasks     int `json:"total_tasks"`
	CompletedTasks int `json:"completed_tasks"`
	RemainingTasks int `json:"remaining_tasks"`
	CompletionRate int `json:"completion_rate"` // процент выполнения
}

// CalculateProgress вычисляет прогресс по предмету
func CalculateProgress(subject Subject) ProgressInfo { // принимает Subject, не *Subject
	total := len(subject.Tasks) + len(subject.Completed)
	completed := len(subject.Completed)

	var completionRate int
	if total > 0 {
		completionRate = (completed * 100) / total
	}

	return ProgressInfo{
		TotalTasks:     total,
		CompletedTasks: completed,
		RemainingTasks: len(subject.Tasks),
		CompletionRate: completionRate,
	}
}
