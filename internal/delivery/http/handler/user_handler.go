package handler

import (
	"encoding/json"
	"net/http"

	"go-enterprise-template/internal/usecase"
	"go-enterprise-template/pkg/errors"
	"go-enterprise-template/pkg/logger"

	"github.com/go-chi/chi/v5"
)

type UserHandler struct {
	userUC *usecase.UserUsecase
	log    *logger.Logger
}

func NewUserHandler(userUC *usecase.UserUsecase, log *logger.Logger) *UserHandler {
	return &UserHandler{
		userUC: userUC,
		log:    log,
	}
}

// RegisterRequest payload
type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

// CreateUser handles user registration
func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, errors.BadRequest("Invalid request body"))
		return
	}

	user, err := h.userUC.Register(r.Context(), req.Name, req.Email, req.Password, req.Role)
	if err != nil {
		h.respondError(w, err)
		return
	}

	h.respondJSON(w, http.StatusCreated, user)
}

// GetUser handles fetching user details
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	user, err := h.userUC.GetUser(r.Context(), id)
	if err != nil {
		h.respondError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, user)
}

// respondJSON helper
func (h *UserHandler) respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data": payload,
	})
}

// respondError helper
func (h *UserHandler) respondError(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")

	var appErr *errors.AppError
	if e, ok := err.(*errors.AppError); ok {
		appErr = e
	} else {
		appErr = errors.InternalServerError(err)
	}

	w.WriteHeader(appErr.Status)
	json.NewEncoder(w).Encode(appErr)
}
