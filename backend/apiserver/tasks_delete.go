package apiserver

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"tasktracker/store"
)

func (s *ApiServer) DeleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	userId, ok := r.Context().Value(userIdKey).(int64)
	if !ok {
		WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	taskIdStr := r.PathValue("task_id")
	if taskIdStr == "" {
		WriteError(w, http.StatusBadRequest, "Invalid task id")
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

	if !CanDeleteTask(role, userId, *task) {
		WriteError(w, http.StatusForbidden, "Permission denied")
		return
	}

	if err := s.store.Tasks.DeleteTaskById(r.Context(), taskId); err != nil {
		log.Printf("failed to delete task %d: %v", taskId, err)
		WriteError(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
