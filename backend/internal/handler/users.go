package handler

import (
	"log/slog"
	"net/http"

	"github.com/taskflow/backend/internal/model"
	"github.com/taskflow/backend/internal/store"
)

type UserHandler struct {
	store *store.Store
	log   *slog.Logger
}

func NewUserHandler(store *store.Store, log *slog.Logger) *UserHandler {
	return &UserHandler{store: store, log: log}
}

func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
	users, err := h.store.ListUsers(r.Context())
	if err != nil {
		h.log.Error("list users", "err", err)
		WriteError(w, http.StatusInternalServerError, "internal error", nil)
		return
	}
	if users == nil {
		users = []model.User{}
	}
	WriteJSON(w, http.StatusOK, map[string]interface{}{"users": users})
}
