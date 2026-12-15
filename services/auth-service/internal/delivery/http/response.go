package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/steax/auth-service/internal/domain"
)

// writeJSON сериализует body в JSON с заданным статус-кодом.
func writeJSON(w http.ResponseWriter, status int, body interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if body != nil {
		_ = json.NewEncoder(w).Encode(body)
	}
}

// errorBody — канонический JSON-конверт ошибки.
type errorBody struct {
	Error string `json:"error"`
}

// writeError маппит доменные ошибки на HTTP-статусы.
func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError

	var verr *domain.ValidationError
	switch {
	case errors.As(err, &verr):
		status = http.StatusBadRequest
	case errors.Is(err, domain.ErrInvalidCreds):
		status = http.StatusUnauthorized
	case errors.Is(err, domain.ErrUserNotFound):
		status = http.StatusNotFound
	case errors.Is(err, domain.ErrEmailExists), errors.Is(err, domain.ErrUsernameTaken):
		status = http.StatusConflict
	default:
		status = http.StatusInternalServerError
	}
	writeJSON(w, status, errorBody{Error: err.Error()})
}
