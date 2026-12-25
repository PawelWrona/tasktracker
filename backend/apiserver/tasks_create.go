package apiserver

import (
	"encoding/json"
	"log"
	"net/http"
	"tasktracker/store"
	"time"
)

type CreateTaskRequest struct {
	CreatedByUserId  int64      `json:"created_by_user_id"`
	AssignedToUserId *int64     `json:"assigned_to_user_id"`
	Title            string     `json:"title"`
	Description      string     `json:"description"`
	Status           string     `json:"status"`
	Priority         string     `json:"priority"`
	DueDate          *time.Time `json:"due_date"`
}

func (r *CreateTaskRequest) Validate() map[string]string {
	problems := make(map[string]string)

	if r.Title == "" {
		problems["title"] = "Title is required"
	}

	if r.Status != "" && !store.IsValidTaskStatus(r.Status) {
		problems["status"] = "Incorrect status"
	}

	if r.Priority != "" && !store.IsValidTaskPriority(r.Priority) {
		problems["priority"] = "Incorrect priority"
	}

	return problems
}

func (r *CreateTaskRequest) SetDefaults() {
	if r.Status == "" {
		r.Status = store.TaskStatusTodo
	}

	if r.Priority == "" {
		r.Priority = store.TaskPriorityMedium
	}
}

func (s *ApiServer) CreateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var req CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if problems := req.Validate(); len(problems) > 0 {
		WriteValidationError(w, problems)
		return
	}

	req.SetDefaults()

	createdByUserId, ok := r.Context().Value(userIdKey).(int64)
	if !ok {
		WriteError(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	_, err := s.store.Tasks.CreateTask(
		r.Context(),
		store.CreateTaskParams{
			CreatedByUserId:  createdByUserId,
			AssignedToUserId: req.AssignedToUserId,
			Title:            req.Title,
			Description:      req.Description,
			Status:           req.Status,
			Priority:         req.Priority,
			DueDate:          req.DueDate,
		},
	)
	if err != nil {
		log.Printf("failed to create task: %v", err)
		WriteError(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	w.WriteHeader(http.StatusCreated)
}
