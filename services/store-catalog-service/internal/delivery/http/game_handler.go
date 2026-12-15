package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/steax/store-catalog-service/internal/domain"
)

type GameHandler struct {
	usecase domain.GameUsecase
}

func NewGameHandler(usecase domain.GameUsecase) *GameHandler {
	return &GameHandler{usecase: usecase}
}

func (h *GameHandler) RegisterRoutes(r chi.Router) {
	r.Get("/games", h.listPublished)
	r.Get("/games/{id}", h.get)
	r.Get("/games/{id}/builds", h.listBuilds)
	r.Get("/health", h.health)

	// developer
	r.Post("/games", h.create)
	r.Post("/games/{id}/submit", h.submit)
	r.Post("/games/{id}/builds", h.addBuild)
	r.Get("/my/games", h.myGames)

	// moderator
	r.Get("/moderation-queue", h.moderationQueue)
	r.Post("/games/{id}/moderation", h.moderate)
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
	case errors.Is(err, domain.ErrGameNotFound):
		status = http.StatusNotFound
	case errors.Is(err, domain.ErrForbidden), errors.Is(err, domain.ErrInvalidStatus), errors.Is(err, domain.ErrGameNotPending):
		status = http.StatusForbidden
	}
	writeJSON(w, status, errorBody{Error: err.Error()})
}

// requireUser проверяет инжектированные шлюзом X-User-ID / X-User-Role.
func requireUser(w http.ResponseWriter, r *http.Request, roles ...string) (string, bool) {
	uid := r.Header.Get("X-User-ID")
	if uid == "" {
		writeJSON(w, http.StatusUnauthorized, errorBody{Error: "missing X-User-ID header"})
		return "", false
	}
	if len(roles) == 0 {
		return uid, true
	}
	role := r.Header.Get("X-User-Role")
	for _, allowed := range roles {
		if role == allowed {
			return uid, true
		}
	}
	writeJSON(w, http.StatusForbidden, errorBody{Error: "forbidden: requires role " + strings.Join(roles, " or ")})
	return "", false
}

func (h *GameHandler) listPublished(w http.ResponseWriter, r *http.Request) {
	games, err := h.usecase.ListPublished(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	if games == nil {
		games = []*domain.Game{}
	}
	writeJSON(w, http.StatusOK, games)
}

func (h *GameHandler) get(w http.ResponseWriter, r *http.Request) {
	g, err := h.usecase.Get(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, g)
}

func (h *GameHandler) create(w http.ResponseWriter, r *http.Request) {
	uid, ok := requireUser(w, r, "developer")
	if !ok {
		return
	}
	var req domain.CreateGameRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: "invalid JSON body"})
		return
	}
	g, err := h.usecase.Create(r.Context(), uid, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, g)
}

func (h *GameHandler) submit(w http.ResponseWriter, r *http.Request) {
	uid, ok := requireUser(w, r, "developer")
	if !ok {
		return
	}
	g, err := h.usecase.Submit(r.Context(), uid, chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, g)
}

func (h *GameHandler) addBuild(w http.ResponseWriter, r *http.Request) {
	uid, ok := requireUser(w, r, "developer")
	if !ok {
		return
	}
	var req domain.CreateBuildRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: "invalid JSON body"})
		return
	}
	b, err := h.usecase.AddBuild(r.Context(), uid, chi.URLParam(r, "id"), req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, b)
}

func (h *GameHandler) listBuilds(w http.ResponseWriter, r *http.Request) {
	builds, err := h.usecase.ListBuilds(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, err)
		return
	}
	if builds == nil {
		builds = []*domain.Build{}
	}
	writeJSON(w, http.StatusOK, builds)
}

func (h *GameHandler) myGames(w http.ResponseWriter, r *http.Request) {
	uid, ok := requireUser(w, r, "developer")
	if !ok {
		return
	}
	games, err := h.usecase.ListByDeveloper(r.Context(), uid)
	if err != nil {
		writeError(w, err)
		return
	}
	if games == nil {
		games = []*domain.Game{}
	}
	writeJSON(w, http.StatusOK, games)
}

func (h *GameHandler) moderationQueue(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r, "moderator"); !ok {
		return
	}
	games, err := h.usecase.ListPending(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	if games == nil {
		games = []*domain.Game{}
	}
	writeJSON(w, http.StatusOK, games)
}

func (h *GameHandler) moderate(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r, "moderator"); !ok {
		return
	}
	var req domain.ModerationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: "invalid JSON body"})
		return
	}
	g, err := h.usecase.Moderate(r.Context(), chi.URLParam(r, "id"), req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, g)
}

func (h *GameHandler) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "store-catalog-service"})
}
