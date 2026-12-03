package apiserver

import (
	"encoding/json"
	"log"
	"net/http"
)

type ErrorResponse struct {
	Message string            `json:"message"`
	Errors  map[string]string `json:"errors,omitempty"`
}

func WriteValidationError(w http.ResponseWriter, problems map[string]string) {
	WriteJSON(w, http.StatusBadRequest, ErrorResponse{Message: "Validation failed", Errors: problems})
}

func WriteError(w http.ResponseWriter, status int, message string) {
	WriteJSON(w, status, ErrorResponse{Message: message})
}

func WriteJSON(w http.ResponseWriter, status int, data any) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		log.Printf("failed to marshal JSON: %v", err)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)

		_, _ = w.Write([]byte(
			`{"message":"Internal server error"}` + "\n",
		))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(append(jsonData, '\n')); err != nil {
		log.Printf("faield to write JSON response: %v", err)
	}
}
