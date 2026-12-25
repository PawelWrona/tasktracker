package apiserver

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"tasktracker/optional"
	"tasktracker/store"
	"time"
)

type UpdateTaskRequest struct {
	AssignedToUserId optional.Optional[int64]     `json:"assigned_to_user_id"`
	Title            optional.Optional[string]    `json:"title"`
	Description      optional.Optional[string]    `json:"description"`
	Status           optional.Optional[string]    `json:"status"`
	Priority         optional.Optional[string]    `json:"priority"`
	DueDate          optional.Optional[time.Time] `json:"due_date"`
}

func (r *UpdateTaskRequest) Validate() map[string]string {
	problems := make(map[string]string)

	if r.Title.Set {
		if r.Title.Value == nil {
			problems["title"] = "Title cannot be null"
		} else if strings.TrimSpace(*r.Title.Value) == "" {
			problems["title"] = "Title cannot be empty"
		} else if len(*r.Title.Value) > 255 {
			problems["title"] = "Title cannot exceed 255 characters"
		}
	}

	if r.Status.Set {
		if r.Status.Value == nil {
			problems["status"] = "Status cannot be null"
		} else if !store.IsValidTaskStatus(*r.Status.Value) {
			problems["status"] = "Incorrect status"
		}
	}

	if r.Priority.Set {
		if r.Priority.Value == nil {
			problems["priority"] = "Priority cannot be null"
		} else if !store.IsValidTaskPriority(*r.Priority.Value) {
			problems["priority"] = "Incorrect priority"
		}
	}

	if r.AssignedToUserId.Set && r.AssignedToUserId.Value != nil {
		if *r.AssignedToUserId.Value <= 0 {
			problems["assigned_to_user_id"] = "Invalid user ID"
		}
	}

	return problems
}

func (s *ApiServer) UpdateTaskHandler(w http.ResponseWriter, r *http.Request) {
	userId, ok := r.Context().Value(userIdKey).(int64)
	if !ok {
		WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	taskIdStr := r.PathValue("task_id")
	if taskIdStr == "" {
		WriteError(w, http.StatusNotFound, "Invalid task id")
		return
	}

	taskId, err := strconv.ParseInt(taskIdStr, 10, 64)
	if err != nil || taskId <= 0 {
		WriteError(w, http.StatusBadRequest, "Invalid task id")
		return
	}

	role, err := s.store.Users.RoleByUserId(r.Context(), userId)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	task, err := s.store.Tasks.ById(r.Context(), taskId)
	if err != nil {
		if errors.Is(err, store.ErrTaskNotFound) {
			WriteError(w, http.StatusNotFound, "Task not found")
			return
		}

		log.Printf("failed to fetch task by id %d: %v", taskId, err)
		WriteError(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	var req UpdateTaskRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	hasRestrictedFields := req.Title.Set ||
		req.Description.Set ||
		req.Priority.Set ||
		req.AssignedToUserId.Set ||
		req.DueDate.Set

	canEdit := CanEditTask(role, userId, *task)
	canChangeStatus := CanChangeTaskStatus(role, userId, *task)

	if !canChangeStatus {
		WriteError(w, http.StatusForbidden, "Permission denied")
		return
	}

	if hasRestrictedFields && !canEdit {
		WriteError(w, http.StatusForbidden, "Permission denied")
		return
	}

	if !hasRestrictedFields && !req.Status.Set {
		WriteError(w, http.StatusBadRequest, "No fields to update")
		return
	}

	if problems := req.Validate(); len(problems) > 0 {
		WriteValidationError(w, problems)
		return
	}

	params := store.UpdateTaskParams{
		AssignedToUserId: req.AssignedToUserId,
		Title:            req.Title,
		Description:      req.Description,
		Status:           req.Status,
		Priority:         req.Priority,
		DueDate:          req.DueDate,
	}

	_, err = s.store.Tasks.UpdateTask(r.Context(), taskId, params)
	if err != nil {
		if errors.Is(err, store.ErrTaskNotFound) {
			WriteError(w, http.StatusNotFound, "Task not found")
			return
		}

		log.Printf("failed to update task: %v", err)
		WriteError(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
