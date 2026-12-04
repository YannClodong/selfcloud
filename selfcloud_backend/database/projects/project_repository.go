package database_projects

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IProjectRepository interface {
	CreateProject(ctx context.Context, entity *ProjectEntity) error
	ListProjects(ctx context.Context) ([]ProjectEntity, error)
	GetProjectById(ctx context.Context, id uuid.UUID, opts GetProjectByIdOptions) (*ProjectEntity, error)
	DeleteProject(ctx context.Context, id uuid.UUID) error
}

type ProjectRepository struct {
	db *gorm.DB
}

func NewProjectRepository(db *gorm.DB) *ProjectRepository {
	return &ProjectRepository{db: db}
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

type GetProjectByIdOptions struct {
	IncludeOrganization bool
}

func (i ProjectRepository) GetProjectById(ctx context.Context, id uuid.UUID, opts GetProjectByIdOptions) (*ProjectEntity, error) {
	var project ProjectEntity
	query := i.db.WithContext(ctx)
	if opts.IncludeOrganization {
		query = query.Preload("Organization")
	}
	err := query.First(&project, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &project, nil
}

func (i ProjectRepository) DeleteProject(ctx context.Context, id uuid.UUID) error {
	res := i.db.WithContext(ctx).Delete(&ProjectEntity{}, "id = ?", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
