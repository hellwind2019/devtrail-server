package server

import (
	"context"

	storer "github.com/hellwind2019/devtrail-server/internal/storer"
)

type Server struct {
	storer *storer.SQLiteStorer
}

func (s *Server) GetProject(ctx context.Context, id uint) (*storer.Project, error) {
	return s.storer.GetProject(ctx, id)
}

func NewServer(storer *storer.SQLiteStorer) *Server {
	return &Server{
		storer: storer,
	}
}
func (s *Server) CreateProject(ctx context.Context, p *storer.Project) (*storer.Project, error) {
	return s.storer.CreateProject(ctx, p)
}
func (s *Server) ListProjects(ctx context.Context) ([]storer.Project, error) {
	return s.storer.ListProject(ctx)
}
func (s *Server) UpdateProject(ctx context.Context, p *storer.Project) (*storer.Project, error) {
	return s.storer.UpdateProject(ctx, p)
}
func (s *Server) DeleteProject(ctx context.Context, id uint) error {
	return s.storer.DeleteProject(ctx, id)
}
func (s *Server) CreateUser(ctx context.Context, u *storer.User) (*storer.User, error) {
	return s.storer.CreateUser(ctx, u)
}