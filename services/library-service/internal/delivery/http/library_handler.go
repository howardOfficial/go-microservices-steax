package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/steax/library-service/internal/domain"
)

type LibraryHandler struct {
	usecase domain.LibraryUsecase
}

func NewLibraryHandler(usecase domain.LibraryUsecase) *LibraryHandler {
	return &LibraryHandler{usecase: usecase}
}

func (h *LibraryHandler) RegisterRoutes(r chi.Router) {
	r.Get("/library", h.list)
	r.Get("/library/{game_id}/playtime", h.getPlaytime)
	r.Post("/library/{game_id}/playtime", h.addPlaytime)
	r.Get("/health", h.health)
}

func writeJSON(w http.ResponseWriter, status int, body interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if body != nil {
		_ = json.NewEncoder(w).Encode(body)
	}
}

type errorBody struct {
	Error string `json:"error"`
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	var verr *domain.ValidationError
	switch {
	case errors.As(err, &verr):
		status = http.StatusBadRequest
	case errors.Is(err, domain.ErrGameNotOwned):
		status = http.StatusNotFound
	case errors.Is(err, domain.ErrInvalidTime):
		status = http.StatusBadRequest
	}
	writeJSON(w, status, errorBody{Error: err.Error()})
}

func userID(w http.ResponseWriter, r *http.Request) (string, bool) {
	uid := r.Header.Get("X-User-ID")
	if uid == "" {
		writeJSON(w, http.StatusUnauthorized, errorBody{Error: "missing X-User-ID header"})
		return "", false
	}
	return uid, true
}

func (h *LibraryHandler) list(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(w, r)
	if !ok {
		return
	}
	entries, err := h.usecase.List(r.Context(), uid)
	if err != nil {
		writeError(w, err)
		return
	}
	if entries == nil {
		entries = []*domain.Entry{}
	}
	writeJSON(w, http.StatusOK, entries)
}

func (h *LibraryHandler) getPlaytime(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(w, r)
	if !ok {
		return
	}
	pt, err := h.usecase.GetPlaytime(r.Context(), uid, chi.URLParam(r, "game_id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, pt)
}

func (h *LibraryHandler) addPlaytime(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(w, r)
	if !ok {
		return
	}
	var req domain.PlaytimeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: "invalid JSON body"})
		return
	}
	pt, err := h.usecase.AddPlaytime(r.Context(), uid, chi.URLParam(r, "game_id"), req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, pt)
}

func (h *LibraryHandler) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "library-service"})
}
