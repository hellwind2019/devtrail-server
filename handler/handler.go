package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	storer "github.com/hellwind2019/devtrail-server/internal/storer"
	"github.com/hellwind2019/devtrail-server/server"
)

type Handler struct {
	ctx    context.Context
	server *server.Server
}

func NewHandler(srv *server.Server) *Handler {
	return &Handler{
		ctx:    context.Background(),
		server: srv,
	}
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// ...existing code...
func (h *Handler) createProject(w http.ResponseWriter, r *http.Request) {
	var p ProjectRequest
	err := json.NewDecoder(r.Body).Decode(&p)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	product, err := h.server.CreateProject(h.ctx, toStoreProject(p))
	if err != nil {
		http.Error(w, "Failed to create project", http.StatusInternalServerError)
		return
	}
	res := toResponseProject(*product)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(res)
}
func toStoreProject(p ProjectRequest) *storer.Project {
	return &storer.Project{
		Name:        p.Name,
		Description: p.Description,
		Deadline:    p.Deadline,
		UserID:      p.UserID,
	}
}
func toResponseProject(p storer.Project) *ProjectResponse {
	var userResp *UserResponse
	if p.User.ID != 0 {
		userResp = &UserResponse{
			ID:       p.User.ID,
			Username: p.User.Username,
			Email:    p.User.Email,
		}
	}
	var commits []CommitResponse
	for _, c := range p.Commits {
		commits = append(commits, CommitResponse{
			ID:      c.ID,
			Message: c.Message,
			Rating:  c.Rating,
			Date:    c.Date,
		})
	}
	return &ProjectResponse{
		ID:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		Deadline:    p.Deadline,
		User:        userResp,
		Commits:     commits,
	}
}

func (h *Handler) listProjects(w http.ResponseWriter, r *http.Request) {
	projects, err := h.server.ListProjects(h.ctx)
	if err != nil {
		http.Error(w, "Failed to get projects", http.StatusInternalServerError)
		return
	}
	var response []ProjectResponse
	for _, p := range projects {
		response = append(response, *toResponseProject(p))
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
func (h *Handler) getProject(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	i, _ := strconv.ParseInt(id, 10, 64)
	project, err := h.server.GetProject(h.ctx, uint(i))
	if err != nil {
		http.Error(w, "Failed to get project", http.StatusInternalServerError)
		return
	}
	res := toResponseProject(*project)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}
func (h *Handler) updateProject(w http.ResponseWriter, r *http.Request) {

	var p ProjectRequest
	err := json.NewDecoder(r.Body).Decode(&p)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	project, err := h.server.UpdateProject(h.ctx, toStoreProject(p))
	if err != nil {
		http.Error(w, "Failed to update project", http.StatusInternalServerError)
		return
	}
	res := toResponseProject(*project)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}
func (h *Handler) deleteProject(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	i, _ := strconv.ParseInt(id, 10, 64)
	err := h.server.DeleteProject(h.ctx, uint(i))
	if err != nil {
		http.Error(w, "Failed to delete project", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) createUser(w http.ResponseWriter, r *http.Request) {
	var u storer.User
	err := json.NewDecoder(r.Body).Decode(&u)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	user, err := h.server.CreateUser(h.ctx, &u)
	if err != nil {
		http.Error(w, "Failed to create user", http.StatusInternalServerError)
		return
	}
	res := UserResponse{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(res)
}
