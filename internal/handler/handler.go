package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"

	"wallet/internal/repository"
	"wallet/internal/service"
)

type WalletService interface {
	Apply(ctx context.Context, id uuid.UUID, op string, amount int64) (int64, error)
	Balance(ctx context.Context, id uuid.UUID) (int64, error)
}

type Handler struct {
	svc WalletService
}

func New(svc WalletService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Routes() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)

	r.Post("/api/v1/wallet", h.operate)
	r.Get("/api/v1/wallets/{id}", h.balance)
	return r
}

type operationRequest struct {
	WalletID      uuid.UUID `json:"walletId"`
	OperationType string    `json:"operationType"`
	Amount        int64     `json:"amount"`
}

func (h *Handler) operate(w http.ResponseWriter, r *http.Request) {
	var req operationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.WalletID == uuid.Nil {
		writeError(w, http.StatusBadRequest, "walletId is required")
		return
	}

	balance, err := h.svc.Apply(r.Context(), req.WalletID, req.OperationType, req.Amount)
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"walletId": req.WalletID,
		"balance":  balance,
	})
}

func (h *Handler) balance(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid wallet id")
		return
	}

	balance, err := h.svc.Balance(r.Context(), id)
	switch {
	case errors.Is(err, repository.ErrWalletNotFound):
		writeError(w, http.StatusNotFound, "wallet not found")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "internal error")
	default:
		writeJSON(w, http.StatusOK, map[string]any{"walletId": id, "balance": balance})
	}
}

func writeOperationError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidAmount), errors.Is(err, service.ErrUnknownOperation):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, repository.ErrWalletNotFound):
		writeError(w, http.StatusNotFound, "wallet not found")
	case errors.Is(err, repository.ErrInsufficientFunds):
		writeError(w, http.StatusUnprocessableEntity, "insufficient funds")
	default:
		writeError(w, http.StatusInternalServerError, "internal error")
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
