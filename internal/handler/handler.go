package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"

	"github.com/space-aditya/go_todo/internal/model"
	"github.com/space-aditya/go_todo/internal/store"
)

type Handler struct {
	store  store.Storer
	logger *zap.SugaredLogger
}

func New(s store.Storer, logger *zap.SugaredLogger) *Handler {
	return &Handler{store: s, logger: logger}
}

// RegisterRoutes remains unchanged
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Get("/", h.DefaultPage)
	r.Route("/todos", func(r chi.Router) {
		r.Get("/", h.List)
		r.Post("/", h.Create)
		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", h.Get)
			r.Put("/", h.Update)
			r.Delete("/", h.Delete)
		})
	})
}

func (h *Handler) DefaultPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("<h1>Welcome to the Todo API</h1><p>Use the /todos endpoint to manage your tasks.</p>"))
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.CreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, model.ErrInvalidPayload)
		return
	}
	req.Task = strings.TrimSpace(req.Task)
	if req.Task == "" {
		respondError(w, http.StatusBadRequest, model.ErrMissingTask)
		return
	}

	dueDate, err := parseDueDate(req.DueDate)
	if err != nil {
		respondError(w, http.StatusBadRequest, err)
		return
	}

	item, err := h.store.Create(req.Task, dueDate)
	if err != nil {
		h.logger.Errorw("create todo failed", "error", err)
		respondError(w, http.StatusInternalServerError, model.ErrInvalidPayload)
		return
	}
	respondJSON(w, http.StatusCreated, item.ToResponse())
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	item, ok, err := h.store.Get(id)
	if err != nil {
		h.logger.Errorw("get todo failed", "id", id, "error", err)
		respondError(w, http.StatusInternalServerError, model.ErrInvalidPayload)
		return
	}
	if !ok {
		http.NotFound(w, r)
		return
	}
	respondJSON(w, http.StatusOK, item.ToResponse())
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	includeCompleted := strings.EqualFold(r.URL.Query().Get("include_completed"), "true")

	items, err := h.store.List(includeCompleted)
	if err != nil {
		h.logger.Errorw("list todos failed", "error", err)
		respondError(w, http.StatusInternalServerError, model.ErrInvalidPayload)
		return
	}

	resp := make([]model.Response, 0, len(items))
	for _, item := range items {
		resp = append(resp, item.ToResponse())
	}
	respondJSON(w, http.StatusOK, resp)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	var req model.UpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, model.ErrInvalidPayload)
		return
	}

	if req.Task != nil {
		trimmed := strings.TrimSpace(*req.Task)
		req.Task = &trimmed
		if *req.Task == "" {
			respondError(w, http.StatusBadRequest, model.ErrMissingTask)
			return
		}
	}

	item, ok, err := h.store.Update(id, req)
	if err != nil {
		h.logger.Errorw("update todo failed", "id", id, "error", err)
		respondError(w, http.StatusBadRequest, err)
		return
	}
	if !ok {
		http.NotFound(w, r)
		return
	}
	respondJSON(w, http.StatusOK, item.ToResponse())
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	deleted, err := h.store.Delete(id)
	if err != nil {
		h.logger.Errorw("delete todo failed", "id", id, "error", err)
		respondError(w, http.StatusInternalServerError, model.ErrInvalidPayload)
		return
	}
	if !deleted {
		http.NotFound(w, r)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- Helpers (unchanged) ---
func parseID(r *http.Request) (int64, error) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		return 0, model.ErrNotFound
	}
	return id, nil
}

func parseDueDate(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, model.ErrInvalidDueDate
	}
	if t, err := time.Parse("2006-01-02", value); err == nil {
		return t.UTC(), nil
	}
	if t, err := time.Parse(time.RFC3339, value); err == nil {
		return t.UTC(), nil
	}
	return time.Time{}, model.ErrInvalidDueDate
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, err error) {
	respondJSON(w, status, map[string]string{"error": err.Error()})
}
