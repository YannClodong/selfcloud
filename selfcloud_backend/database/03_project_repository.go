package database

import (
	"context"

	"gorm.io/gorm"
)

type IProjectRepository interface {
	CreateProject(ctx context.Context, entity *ProjectEntity) error
	ListProjects(ctx context.Context) ([]ProjectEntity, error)
}

type ProjectRepository struct {
	db *gorm.DB
}

var _ IProjectRepository = &ProjectRepository{}

func (i ProjectRepository) ListProjects(ctx context.Context) ([]ProjectEntity, error) {
	var projects []ProjectEntity
	err := i.db.WithContext(ctx).Find(&projects).Error
	if err != nil {
		return nil, err
	}
	return projects, nil
}

func (i ProjectRepository) CreateProject(ctx context.Context, entity *ProjectEntity) error {
	return i.db.WithContext(ctx).Create(entity).Error
}
