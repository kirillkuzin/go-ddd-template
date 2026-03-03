package handler

import (
	"encoding/json"
	"net/http"

	usecases "github.com/kirillkuzin/go-ddd-template/internal/application/user"
)

type UserHandler struct {
	registerUC *usecases.RegisterUserUseCase
}

func NewUserHandler(registerUC *usecases.RegisterUserUseCase) *UserHandler {
	return &UserHandler{registerUC: registerUC}
}

type registerRequest struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

type registerResponse struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	u, err := h.registerUC.Execute(r.Context(), usecases.RegisterUserCmd{
		Email: req.Email,
		Name:  req.Name,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(registerResponse{
		ID:    u.ID().String(),
		Email: u.Email(),
		Name:  u.Name(),
	})
}
