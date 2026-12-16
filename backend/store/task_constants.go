package store

const (
	TaskStatusTodo       = "todo"
	TaskStatusInProgress = "in_progress"
	TaskStatusInReview   = "in_review"
	TaskStatusDone       = "done"
	TaskPriorityLow      = "low"
	TaskPriorityMedium   = "medium"
	TaskPriorityHigh     = "high"
)

func IsValidTaskStatus(status string) bool {
	switch status {
	case TaskStatusDone,
		TaskStatusInProgress,
		TaskStatusTodo,
		TaskStatusInReview:
		return true
	default:
		return false
	}
}

func IsValidTaskPriority(priority string) bool {
	switch priority {
	case TaskPriorityHigh,
		TaskPriorityLow,
		TaskPriorityMedium:
		return true
	default:
		return false
	}
}
