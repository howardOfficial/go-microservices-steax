package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/steax/billing-wallet-service/internal/domain"
)

type WalletHandler struct {
	usecase domain.WalletUsecase
}

func NewWalletHandler(usecase domain.WalletUsecase) *WalletHandler {
	return &WalletHandler{usecase: usecase}
}

func (h *WalletHandler) RegisterRoutes(r chi.Router) {
	r.Get("/wallet", h.get)
	r.Post("/wallet/topup", h.topup)
	r.Get("/wallet/transactions", h.transactions)
	r.Post("/wallet/payout", h.payout)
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
	case errors.Is(err, domain.ErrWalletNotFound):
		status = http.StatusNotFound
	case errors.Is(err, domain.ErrInsufficientFunds):
		status = http.StatusPaymentRequired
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

func (h *WalletHandler) get(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(w, r)
	if !ok {
		return
	}
	wallet, err := h.usecase.Get(r.Context(), uid)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, wallet)
}

func (h *WalletHandler) topup(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(w, r)
	if !ok {
		return
	}
	var req domain.TopupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: "invalid JSON body"})
		return
	}
	wallet, err := h.usecase.Topup(r.Context(), uid, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, wallet)
}

// payout — выплата разработчику (роль developer проверяет и шлюз, и сервис).
func (h *WalletHandler) payout(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(w, r)
	if !ok {
		return
	}
	if role := r.Header.Get("X-User-Role"); role != "developer" {
		writeJSON(w, http.StatusForbidden, errorBody{Error: "forbidden: requires role developer"})
		return
	}
	var req domain.PayoutRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: "invalid JSON body"})
		return
	}
	wallet, err := h.usecase.Payout(r.Context(), uid, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, wallet)
}

func (h *WalletHandler) transactions(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(w, r)
	if !ok {
		return
	}
	txns, err := h.usecase.ListTransactions(r.Context(), uid)
	if err != nil {
		writeError(w, err)
		return
	}
	if txns == nil {
		txns = []*domain.Transaction{}
	}
	writeJSON(w, http.StatusOK, txns)
}

func (h *WalletHandler) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "billing-wallet-service"})
}
