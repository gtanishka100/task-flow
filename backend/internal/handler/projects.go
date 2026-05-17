package handler

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/taskflow/backend/internal/middleware"
	"github.com/taskflow/backend/internal/model"
	"github.com/taskflow/backend/internal/store"
)

type ProjectHandler struct {
	store *store.Store
	log   *slog.Logger
}

func NewProjectHandler(store *store.Store, log *slog.Logger) *ProjectHandler {
	return &ProjectHandler{store: store, log: log}
}

func (h *ProjectHandler) List(w http.ResponseWriter, r *http.Request) {
	u := middleware.GetUser(r)
	projects, err := h.store.ListProjectsForUser(r.Context(), u.UserID)
	if err != nil {
		h.log.Error("list projects", "err", err)
		WriteError(w, http.StatusInternalServerError, "internal error", nil)
		return
	}
	if projects == nil {
		projects = []model.Project{}
	}
	WriteJSON(w, http.StatusOK, map[string]interface{}{"projects": projects})
}

func (h *ProjectHandler) Create(w http.ResponseWriter, r *http.Request) {
	u := middleware.GetUser(r)
	var req struct {
		Name        string  `json:"name"`
		Description *string `json:"description"`
	}
	if err := Decode(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		WriteError(w, http.StatusBadRequest, "validation failed", map[string]string{"name": "is required"})
		return
	}

	project, err := h.store.CreateProject(r.Context(), uuid.New().String(), req.Name, req.Description, u.UserID)
	if err != nil {
		h.log.Error("create project", "err", err)
		WriteError(w, http.StatusInternalServerError, "internal error", nil)
		return
	}
	WriteJSON(w, http.StatusCreated, project)
}

func (h *ProjectHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	project, err := h.store.GetProjectByID(r.Context(), id)
	if err != nil {
		h.log.Error("get project", "err", err)
		WriteError(w, http.StatusInternalServerError, "internal error", nil)
		return
	}
	if project == nil {
		WriteError(w, http.StatusNotFound, "not found", nil)
		return
	}

	tasks, err := h.store.ListTasksByProject(r.Context(), id, store.TaskFilter{})
	if err != nil {
		h.log.Error("list tasks", "err", err)
		WriteError(w, http.StatusInternalServerError, "internal error", nil)
		return
	}
	if tasks == nil {
		tasks = []model.Task{}
	}

	WriteJSON(w, http.StatusOK, map[string]interface{}{
		"id":          project.ID,
		"name":        project.Name,
		"description": project.Description,
		"owner_id":    project.OwnerID,
		"created_at":  project.CreatedAt,
		"tasks":       tasks,
	})
}

func (h *ProjectHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	u := middleware.GetUser(r)

	project, err := h.store.GetProjectByID(r.Context(), id)
	if err != nil {
		h.log.Error("get project", "err", err)
		WriteError(w, http.StatusInternalServerError, "internal error", nil)
		return
	}
	if project == nil {
		WriteError(w, http.StatusNotFound, "not found", nil)
		return
	}
	if project.OwnerID != u.UserID {
		WriteError(w, http.StatusForbidden, "forbidden", nil)
		return
	}

	var req struct {
		Name        *string `json:"name"`
		Description *string `json:"description"`
	}
	if err := Decode(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}
	if req.Name != nil && strings.TrimSpace(*req.Name) == "" {
		WriteError(w, http.StatusBadRequest, "validation failed", map[string]string{"name": "cannot be empty"})
		return
	}

	updated, err := h.store.UpdateProject(r.Context(), id, req.Name, req.Description)
	if err != nil {
		h.log.Error("update project", "err", err)
		WriteError(w, http.StatusInternalServerError, "internal error", nil)
		return
	}
	WriteJSON(w, http.StatusOK, updated)
}

func (h *ProjectHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	u := middleware.GetUser(r)

	project, err := h.store.GetProjectByID(r.Context(), id)
	if err != nil {
		h.log.Error("get project", "err", err)
		WriteError(w, http.StatusInternalServerError, "internal error", nil)
		return
	}
	if project == nil {
		WriteError(w, http.StatusNotFound, "not found", nil)
		return
	}
	if project.OwnerID != u.UserID {
		WriteError(w, http.StatusForbidden, "forbidden", nil)
		return
	}

	if err := h.store.DeleteProject(r.Context(), id); err != nil {
		h.log.Error("delete project", "err", err)
		WriteError(w, http.StatusInternalServerError, "internal error", nil)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *ProjectHandler) Stats(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	project, err := h.store.GetProjectByID(r.Context(), id)
	if err != nil {
		h.log.Error("get project", "err", err)
		WriteError(w, http.StatusInternalServerError, "internal error", nil)
		return
	}
	if project == nil {
		WriteError(w, http.StatusNotFound, "not found", nil)
		return
	}

	stats, err := h.store.GetProjectStats(r.Context(), id)
	if err != nil {
		h.log.Error("get stats", "err", err)
		WriteError(w, http.StatusInternalServerError, "internal error", nil)
		return
	}
	WriteJSON(w, http.StatusOK, stats)
}
