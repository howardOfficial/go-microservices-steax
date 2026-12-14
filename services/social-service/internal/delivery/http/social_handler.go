package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/steax/social-service/internal/domain"
)

type SocialHandler struct {
	usecase domain.SocialUsecase
}

func NewSocialHandler(usecase domain.SocialUsecase) *SocialHandler {
	return &SocialHandler{usecase: usecase}
}

func (h *SocialHandler) RegisterRoutes(r chi.Router) {
	// друзья
	r.Get("/friends", h.listFriends)
	r.Get("/friends/requests", h.listIncoming)
	r.Post("/friends/requests", h.createRequest)
	r.Post("/friends/requests/{id}/accept", h.acceptRequest)
	r.Post("/friends/requests/{id}/reject", h.rejectRequest)
	r.Delete("/friends/{user_id}", h.removeFriend)

	// онлайн-статус
	r.Post("/presence/heartbeat", h.heartbeat)
	r.Get("/presence/{user_id}", h.presence)

	// отзывы
	r.Post("/games/{id}/reviews", h.createReview)
	r.Get("/games/{id}/reviews", h.listReviews)
	r.Delete("/reviews/{id}", h.deleteReview)

	// репорты
	r.Post("/reports", h.createReport)
	r.Get("/reports", h.listReports)
	r.Post("/reports/{id}/resolve", h.resolveReport)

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
	case errors.Is(err, domain.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, domain.ErrForbidden), errors.Is(err, domain.ErrAlreadyFriends),
		errors.Is(err, domain.ErrRequestExists), errors.Is(err, domain.ErrReviewExists),
		errors.Is(err, domain.ErrReportResolved):
		status = http.StatusForbidden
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

// --- Друзья ---

func (h *SocialHandler) createRequest(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(w, r)
	if !ok {
		return
	}
	var req domain.CreateFriendRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: "invalid JSON body"})
		return
	}
	fr, err := h.usecase.CreateFriendRequest(r.Context(), uid, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, fr)
}

func (h *SocialHandler) listIncoming(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(w, r)
	if !ok {
		return
	}
	reqs, err := h.usecase.ListIncoming(r.Context(), uid)
	if err != nil {
		writeError(w, err)
		return
	}
	if reqs == nil {
		reqs = []*domain.FriendRequest{}
	}
	writeJSON(w, http.StatusOK, reqs)
}

func (h *SocialHandler) acceptRequest(w http.ResponseWriter, r *http.Request) {
	h.respond(w, r, domain.RequestAccepted)
}

func (h *SocialHandler) rejectRequest(w http.ResponseWriter, r *http.Request) {
	h.respond(w, r, domain.RequestRejected)
}

func (h *SocialHandler) respond(w http.ResponseWriter, r *http.Request, status string) {
	uid, ok := userID(w, r)
	if !ok {
		return
	}
	fr, err := h.usecase.RespondRequest(r.Context(), uid, chi.URLParam(r, "id"), status)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, fr)
}

func (h *SocialHandler) listFriends(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(w, r)
	if !ok {
		return
	}
	friends, err := h.usecase.ListFriends(r.Context(), uid)
	if err != nil {
		writeError(w, err)
		return
	}
	if friends == nil {
		friends = []*domain.Friend{}
	}
	writeJSON(w, http.StatusOK, friends)
}

func (h *SocialHandler) removeFriend(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(w, r)
	if !ok {
		return
	}
	if err := h.usecase.RemoveFriend(r.Context(), uid, chi.URLParam(r, "user_id")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "removed"})
}

// --- Онлайн-статус ---

func (h *SocialHandler) heartbeat(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(w, r)
	if !ok {
		return
	}
	p, err := h.usecase.Heartbeat(r.Context(), uid)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (h *SocialHandler) presence(w http.ResponseWriter, r *http.Request) {
	p, err := h.usecase.Presence(r.Context(), chi.URLParam(r, "user_id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// --- Отзывы ---

func (h *SocialHandler) createReview(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(w, r)
	if !ok {
		return
	}
	var req domain.CreateReviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: "invalid JSON body"})
		return
	}
	rev, err := h.usecase.CreateReview(r.Context(), uid, chi.URLParam(r, "id"), req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, rev)
}

func (h *SocialHandler) listReviews(w http.ResponseWriter, r *http.Request) {
	reviews, err := h.usecase.ListReviews(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, err)
		return
	}
	if reviews == nil {
		reviews = []*domain.Review{}
	}
	writeJSON(w, http.StatusOK, reviews)
}

func (h *SocialHandler) deleteReview(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(w, r)
	if !ok {
		return
	}
	role := r.Header.Get("X-User-Role")
	if err := h.usecase.DeleteReview(r.Context(), uid, role, chi.URLParam(r, "id")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

// --- Репорты ---

func (h *SocialHandler) createReport(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(w, r)
	if !ok {
		return
	}
	var req domain.CreateReportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: "invalid JSON body"})
		return
	}
	rep, err := h.usecase.CreateReport(r.Context(), uid, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, rep)
}

func (h *SocialHandler) listReports(w http.ResponseWriter, r *http.Request) {
	if role := r.Header.Get("X-User-Role"); role != "moderator" {
		writeJSON(w, http.StatusForbidden, errorBody{Error: "forbidden: requires role moderator"})
		return
	}
	reports, err := h.usecase.ListOpenReports(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	if reports == nil {
		reports = []*domain.Report{}
	}
	writeJSON(w, http.StatusOK, reports)
}

func (h *SocialHandler) resolveReport(w http.ResponseWriter, r *http.Request) {
	if role := r.Header.Get("X-User-Role"); role != "moderator" {
		writeJSON(w, http.StatusForbidden, errorBody{Error: "forbidden: requires role moderator"})
		return
	}
	var req domain.ResolveReportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: "invalid JSON body"})
		return
	}
	rep, err := h.usecase.ResolveReport(r.Context(), chi.URLParam(r, "id"), req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rep)
}

func (h *SocialHandler) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "social-service"})
}
