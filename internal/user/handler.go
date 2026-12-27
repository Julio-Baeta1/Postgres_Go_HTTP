package user

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"Postgres_Go_HTTP/internal/httpx"
)

type Handler struct{ store *Store }

func NewHandler(store *Store) *Handler { return &Handler{store: store} }

func (h *Handler) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/users", h.list)
	mux.HandleFunc("POST /api/users", h.create)
	mux.HandleFunc("GET /api/users/{id}", h.get)
	mux.HandleFunc("PUT /api/users/{id}", h.update)
	mux.HandleFunc("DELETE /api/users/{id}", h.delete)
}

type payload struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

func (p *payload) validate() string {
	p.Email = strings.TrimSpace(p.Email)
	p.Name = strings.TrimSpace(p.Name)
	switch {
	case p.Email == "":
		return "email is required"
	case !strings.Contains(p.Email, "@"):
		return "email is invalid"
	case p.Name == "":
		return "name is required"
	}
	return ""
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	users, err := h.store.List(r.Context())
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not list users")
		return
	}
	httpx.JSON(w, http.StatusOK, users)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var input payload
	if err := httpx.Decode(w, r, &input); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if msg := input.validate(); msg != "" {
		httpx.Error(w, http.StatusBadRequest, msg)
		return
	}
	u, err := h.store.Create(r.Context(), input.Email, input.Name)
	switch {
	case errors.Is(err, ErrEmailTaken):
		httpx.Error(w, http.StatusConflict, "email already taken")
	case err != nil:
		httpx.Error(w, http.StatusInternalServerError, "could not create user")
	default:
		httpx.JSON(w, http.StatusCreated, u)
	}
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	u, err := h.store.Get(r.Context(), id)
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, "user not found")
	case err != nil:
		httpx.Error(w, http.StatusInternalServerError, "could not get user")
	default:
		httpx.JSON(w, http.StatusOK, u)
	}
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	var input payload
	if err := httpx.Decode(w, r, &input); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if msg := input.validate(); msg != "" {
		httpx.Error(w, http.StatusBadRequest, msg)
		return
	}
	u, err := h.store.Update(r.Context(), id, input.Email, input.Name)
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, "user not found")
	case errors.Is(err, ErrEmailTaken):
		httpx.Error(w, http.StatusConflict, "email already taken")
	case err != nil:
		httpx.Error(w, http.StatusInternalServerError, "could not update user")
	default:
		httpx.JSON(w, http.StatusOK, u)
	}
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	err := h.store.Delete(r.Context(), id)
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, "user not found")
	case err != nil:
		httpx.Error(w, http.StatusInternalServerError, "could not delete user")
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func parseID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		httpx.Error(w, http.StatusBadRequest, "invalid user id")
		return 0, false
	}
	return id, true
}
