package handler

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/taskflow/backend/internal/auth"
	"github.com/taskflow/backend/internal/store"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	store     *store.Store
	jwtSecret string
	log       *slog.Logger
}

func NewAuthHandler(store *store.Store, jwtSecret string, log *slog.Logger) *AuthHandler {
	return &AuthHandler{store: store, jwtSecret: jwtSecret, log: log}
}

type registerRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type authResponse struct {
	Token string      `json:"token"`
	User  interface{} `json:"user"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := Decode(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	fields := map[string]string{}
	if strings.TrimSpace(req.Name) == "" {
		fields["name"] = "is required"
	}
	if strings.TrimSpace(req.Email) == "" {
		fields["email"] = "is required"
	}
	if len(req.Password) < 8 {
		fields["password"] = "must be at least 8 characters"
	}
	if len(fields) > 0 {
		WriteError(w, http.StatusBadRequest, "validation failed", fields)
		return
	}

	// Check email uniqueness.
	existing, err := h.store.GetUserByEmail(r.Context(), req.Email)
	if err != nil {
		h.log.Error("get user by email", "err", err)
		WriteError(w, http.StatusInternalServerError, "internal error", nil)
		return
	}
	if existing != nil {
		WriteError(w, http.StatusBadRequest, "validation failed", map[string]string{"email": "already in use"})
		return
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		h.log.Error("bcrypt", "err", err)
		WriteError(w, http.StatusInternalServerError, "internal error", nil)
		return
	}

	user, err := h.store.CreateUser(r.Context(), uuid.New().String(), req.Name, req.Email, string(hashed))
	if err != nil {
		h.log.Error("create user", "err", err)
		WriteError(w, http.StatusInternalServerError, "internal error", nil)
		return
	}

	token, err := auth.GenerateToken(user.ID, user.Email, h.jwtSecret)
	if err != nil {
		h.log.Error("generate token", "err", err)
		WriteError(w, http.StatusInternalServerError, "internal error", nil)
		return
	}

	WriteJSON(w, http.StatusCreated, authResponse{
		Token: token,
		User:  user,
	})
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := Decode(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	fields := map[string]string{}
	if strings.TrimSpace(req.Email) == "" {
		fields["email"] = "is required"
	}
	if strings.TrimSpace(req.Password) == "" {
		fields["password"] = "is required"
	}
	if len(fields) > 0 {
		WriteError(w, http.StatusBadRequest, "validation failed", fields)
		return
	}

	user, err := h.store.GetUserByEmail(r.Context(), req.Email)
	if err != nil {
		h.log.Error("get user", "err", err)
		WriteError(w, http.StatusInternalServerError, "internal error", nil)
		return
	}
	if user == nil {
		WriteError(w, http.StatusUnauthorized, "unauthorized", nil)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		WriteError(w, http.StatusUnauthorized, "unauthorized", nil)
		return
	}

	token, err := auth.GenerateToken(user.ID, user.Email, h.jwtSecret)
	if err != nil {
		h.log.Error("generate token", "err", err)
		WriteError(w, http.StatusInternalServerError, "internal error", nil)
		return
	}

	WriteJSON(w, http.StatusOK, authResponse{
		Token: token,
		User:  user,
	})
}
