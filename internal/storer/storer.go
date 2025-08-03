package storer

import (
	"context"
	"fmt"

	"gorm.io/gorm"
)

type SQLiteStorer struct {
	db *gorm.DB
}

func NewSQLiteStorer(db *gorm.DB) *SQLiteStorer {
	return &SQLiteStorer{
		db: db,
	}
}

func (s *SQLiteStorer) CreateProject(ctx context.Context, p *Project) (*Project, error) {
	err := s.db.WithContext(ctx).Create(p).Error
	if err != nil {
		return nil, fmt.Errorf("failed to create project : %w", err)
	}
	return p, nil
}
func (s *SQLiteStorer) GetProject(ctx context.Context, id uint) (*Project, error) {
	var project Project
	err := s.db.WithContext(ctx).First(&project, id).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get project: %w", err)
	}
	return &project, nil
}
func (s *SQLiteStorer) ListProject(ctx context.Context) ([]Project, error) {
	var projects []Project
	err := s.db.WithContext(ctx).Find(&projects).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get projects: %w", err)
	}
	return projects, nil
}

func (s *SQLiteStorer) UpdateProject(ctx context.Context, p *Project) (*Project, error) {
	err := s.db.WithContext(ctx).Save(p).Error
	if err != nil {
		return nil, fmt.Errorf("failed to update project: %w", err)
	}
	return p, nil
}

func (s *SQLiteStorer) DeleteProject(ctx context.Context, id uint) error {
	err := s.db.WithContext(ctx).Delete(&Project{}, id).Error
	if err != nil {
		return fmt.Errorf("failed to delete project: %w", err)
	}
	return nil
}
func (s *SQLiteStorer) CreateUser(ctx context.Context, u *User) (*User, error) {
	err := s.db.WithContext(ctx).Create(u).Error
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}
	return u, nil
}
