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

type TaskHandler struct {
	store *store.Store
	log   *slog.Logger
}

func NewTaskHandler(store *store.Store, log *slog.Logger) *TaskHandler {
	return &TaskHandler{store: store, log: log}
}

func (h *TaskHandler) List(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")

	project, err := h.store.GetProjectByID(r.Context(), projectID)
	if err != nil {
		h.log.Error("get project", "err", err)
		WriteError(w, http.StatusInternalServerError, "internal error", nil)
		return
	}
	if project == nil {
		WriteError(w, http.StatusNotFound, "not found", nil)
		return
	}

	filter := store.TaskFilter{}
	if s := r.URL.Query().Get("status"); s != "" {
		if !model.IsValidStatus(s) {
			WriteError(w, http.StatusBadRequest, "validation failed", map[string]string{"status": "invalid value"})
			return
		}
		filter.Status = &s
	}
	if a := r.URL.Query().Get("assignee"); a != "" {
		filter.AssigneeID = &a
	}

	tasks, err := h.store.ListTasksByProject(r.Context(), projectID, filter)
	if err != nil {
		h.log.Error("list tasks", "err", err)
		WriteError(w, http.StatusInternalServerError, "internal error", nil)
		return
	}
	if tasks == nil {
		tasks = []model.Task{}
	}
	WriteJSON(w, http.StatusOK, map[string]interface{}{"tasks": tasks})
}

func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")
	u := middleware.GetUser(r)

	project, err := h.store.GetProjectByID(r.Context(), projectID)
	if err != nil {
		h.log.Error("get project", "err", err)
		WriteError(w, http.StatusInternalServerError, "internal error", nil)
		return
	}
	if project == nil {
		WriteError(w, http.StatusNotFound, "not found", nil)
		return
	}

	var req struct {
		Title       string  `json:"title"`
		Description *string `json:"description"`
		Priority    string  `json:"priority"`
		AssigneeID  *string `json:"assignee_id"`
		DueDate     *string `json:"due_date"`
	}
	if err := Decode(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	fields := map[string]string{}
	if strings.TrimSpace(req.Title) == "" {
		fields["title"] = "is required"
	}
	if req.Priority == "" {
		req.Priority = "medium"
	} else if !model.IsValidPriority(req.Priority) {
		fields["priority"] = "must be low, medium, or high"
	}
	if len(fields) > 0 {
		WriteError(w, http.StatusBadRequest, "validation failed", fields)
		return
	}

	task, err := h.store.CreateTask(r.Context(), uuid.New().String(), req.Title, req.Description,
		"todo", req.Priority, projectID, req.AssigneeID, req.DueDate, u.UserID)
	if err != nil {
		h.log.Error("create task", "err", err)
		WriteError(w, http.StatusInternalServerError, "internal error", nil)
		return
	}
	WriteJSON(w, http.StatusCreated, task)
}

func (h *TaskHandler) Update(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "id")

	task, err := h.store.GetTaskByID(r.Context(), taskID)
	if err != nil {
		h.log.Error("get task", "err", err)
		WriteError(w, http.StatusInternalServerError, "internal error", nil)
		return
	}
	if task == nil {
		WriteError(w, http.StatusNotFound, "not found", nil)
		return
	}

	var req struct {
		Title       *string `json:"title"`
		Description *string `json:"description"`
		Status      *string `json:"status"`
		Priority    *string `json:"priority"`
		AssigneeID  *string `json:"assignee_id"`
		DueDate     *string `json:"due_date"`
	}
	if err := Decode(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	fields := map[string]string{}
	if req.Status != nil && !model.IsValidStatus(*req.Status) {
		fields["status"] = "must be todo, in_progress, or done"
	}
	if req.Priority != nil && !model.IsValidPriority(*req.Priority) {
		fields["priority"] = "must be low, medium, or high"
	}
	if req.Title != nil && strings.TrimSpace(*req.Title) == "" {
		fields["title"] = "cannot be empty"
	}
	if len(fields) > 0 {
		WriteError(w, http.StatusBadRequest, "validation failed", fields)
		return
	}

	updates := map[string]interface{}{}
	if req.Title != nil {
		updates["title"] = *req.Title
	}
	if req.Description != nil {
		updates["description"] = req.Description
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}
	if req.Priority != nil {
		updates["priority"] = *req.Priority
	}
	if req.AssigneeID != nil {
		updates["assignee_id"] = req.AssigneeID
	}
	if req.DueDate != nil {
		updates["due_date"] = req.DueDate
	}

	updated, err := h.store.UpdateTask(r.Context(), taskID, updates)
	if err != nil {
		h.log.Error("update task", "err", err)
		WriteError(w, http.StatusInternalServerError, "internal error", nil)
		return
	}
	WriteJSON(w, http.StatusOK, updated)
}

func (h *TaskHandler) Delete(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "id")
	u := middleware.GetUser(r)

	task, err := h.store.GetTaskByID(r.Context(), taskID)
	if err != nil {
		h.log.Error("get task", "err", err)
		WriteError(w, http.StatusInternalServerError, "internal error", nil)
		return
	}
	if task == nil {
		WriteError(w, http.StatusNotFound, "not found", nil)
		return
	}

	// Check: project owner or assignee can delete.
	project, err := h.store.GetProjectByID(r.Context(), task.ProjectID)
	if err != nil {
		h.log.Error("get project", "err", err)
		WriteError(w, http.StatusInternalServerError, "internal error", nil)
		return
	}
	isOwner := project != nil && project.OwnerID == u.UserID
	isCreator := task.CreatedBy != nil && *task.CreatedBy == u.UserID
	if !isOwner && !isCreator {
		WriteError(w, http.StatusForbidden, "forbidden", nil)
		return
	}

	if err := h.store.DeleteTask(r.Context(), taskID); err != nil {
		h.log.Error("delete task", "err", err)
		WriteError(w, http.StatusInternalServerError, "internal error", nil)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
