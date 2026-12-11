package database_projects

import (
	"context"
	"errors"

	database_errors "github.com/YannClodong/selfcloud/selfcloud_backend/database/errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

type IProjectRepository interface {
	CreateProject(ctx context.Context, entity *ProjectEntity) error
	ListProjects(ctx context.Context, filters ...ProjectFilter) ([]ProjectEntity, error)
	GetProjectById(ctx context.Context, id uuid.UUID, opts GetProjectByIdOptions) (*ProjectEntity, error)
	DeleteProject(ctx context.Context, id uuid.UUID) error
}

type ProjectRepository struct {
	db *gorm.DB
}

func NewProjectRepository(db *gorm.DB) *ProjectRepository {
	return &ProjectRepository{db: db}
}

type ProjectFilter interface {
	Apply(query *gorm.DB) *gorm.DB
}

type SearchProjectFilter struct {
	Query string
}

func (f SearchProjectFilter) Apply(query *gorm.DB) *gorm.DB {
	if f.Query != "" {
		query = query.Where("name LIKE ?", "%"+f.Query+"%")
	}
	return query
}

func NewSearchProjectFilter(query string) SearchProjectFilter {
	return SearchProjectFilter{Query: query}
}

var _ IProjectRepository = &ProjectRepository{}

func (i ProjectRepository) ListProjects(ctx context.Context, filters ...ProjectFilter) ([]ProjectEntity, error) {
	var projects []ProjectEntity
	query := i.db.WithContext(ctx)
	for _, filter := range filters {
		query = filter.Apply(query)
	}
	err := query.Find(&projects).Error
	if err != nil {
		return nil, err
	}
	return projects, nil
}

func (i ProjectRepository) CreateProject(ctx context.Context, entity *ProjectEntity) error {
	res := i.db.WithContext(ctx).Create(entity)
	if err := res.Error; err != nil {
		pgError, isPgError := err.(*pgconn.PgError)
		if isPgError {
			if pgError.Code == "23505" && pgError.ConstraintName == "unique_project_name_by_organization" {
				return database_errors.ErrDuplicateProjectName
			}
		}
		return err
	}
	return nil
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
