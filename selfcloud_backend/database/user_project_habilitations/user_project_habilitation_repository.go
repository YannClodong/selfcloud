package database_user_project_habilitations

import (
	"context"

	"github.com/google/uuid"

	"gorm.io/gorm"

	database_projects "github.com/YannClodong/selfcloud/selfcloud_backend/database/projects"
)

type IUserProjectHabilitationRepository interface {
	GetUserProjects(userID string) ([]database_projects.ProjectEntity, error)
	HasHabilitation(ctx context.Context, userID string, projectID uuid.UUID) (bool, error)
}

type UserProjectHabilitationRepository struct {
	db *gorm.DB
}

func NewUserProjectHabilitationRepository(db *gorm.DB) *UserProjectHabilitationRepository {
	return &UserProjectHabilitationRepository{db: db}
}

func (r *UserProjectHabilitationRepository) GetUserProjects(userID string) ([]database_projects.ProjectEntity, error) {
	var userProjects []UserProjectHabilitationEntity

	res := r.db.Where("user_id = ?", userID).Joins("Project").Find(&userProjects)
	if res.Error != nil {
		return nil, res.Error
	}

	projects := make([]database_projects.ProjectEntity, len(userProjects))
	for i, up := range userProjects {
		projects[i] = up.Project
	}

	return projects, nil
}

func (r *UserProjectHabilitationRepository) HasHabilitation(ctx context.Context, userID string, projectID uuid.UUID) (bool, error) {
	var count int64
	res := r.db.WithContext(ctx).Model(&UserProjectHabilitationEntity{}).Where("user_id = ? AND project_id = ?", userID, projectID).Count(&count)
	if res.Error != nil {
		return false, res.Error
	}
	return count > 0, nil
}
