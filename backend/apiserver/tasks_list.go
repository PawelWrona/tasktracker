package apiserver

import (
	"log"
	"net/http"
	"tasktracker/store"
)

type TaskResponse struct {
	store.Task
	AssignedToAvatarUrl *string `json:"assigned_to_avatar_url"`
}

type ListTasksResponse struct {
	Tasks []TaskResponse `json:"tasks"`
}

func (s *ApiServer) ListTasksHandler(w http.ResponseWriter, r *http.Request) {
	tasks, err := s.store.Tasks.All(r.Context())
	if err != nil {
		log.Printf("failed to fetch tasks: %v", err)
		WriteError(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	avatarUrls := make(map[string]string)
	for _, v := range tasks {
		if v.AssignedToAvatarKey != nil && *v.AssignedToAvatarKey != "" {
			_, ok := avatarUrls[*v.AssignedToAvatarKey]
			if !ok {
				avatarUrl, err := s.r2Storage.GetSignedUrl(r.Context(), *v.AssignedToAvatarKey)
				if err != nil {
					log.Printf("failed to create signed url for key %s: %v", *v.AssignedToAvatarKey, err)
					WriteError(w, http.StatusInternalServerError, "Internal server error")
					return
				}

				avatarUrls[*v.AssignedToAvatarKey] = avatarUrl
			}
		}
	}

	taskResponses := make([]TaskResponse, 0, len(tasks))
	for _, v := range tasks {
		var avatarUrl *string

		if v.AssignedToAvatarKey != nil {
			url, exists := avatarUrls[*v.AssignedToAvatarKey]
			if exists {
				avatarUrl = &url
			}
		}

		taskResponses = append(taskResponses, TaskResponse{
			Task:                v.Task,
			AssignedToAvatarUrl: avatarUrl,
		})
	}

	WriteJSON(w, http.StatusOK, ListTasksResponse{Tasks: taskResponses})
}

type ListUserTasksResponse struct {
	Tasks []store.Task `json:"tasks"`
}

func (s *ApiServer) ListUserTasksHandler(w http.ResponseWriter, r *http.Request) {
	userId := r.Context().Value(userIdKey).(int64)

	tasks, err := s.store.Tasks.ByAssignedToUserId(r.Context(), userId)
	if err != nil {
		log.Printf("failed to fetch tasks: %v", err)
		WriteError(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	WriteJSON(w, http.StatusOK, &ListUserTasksResponse{Tasks: tasks})
}
