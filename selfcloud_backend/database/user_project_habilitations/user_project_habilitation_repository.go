package database_user_project_habilitations

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"gorm.io/gorm"

	database_errors "github.com/YannClodong/selfcloud/selfcloud_backend/database/errors"
	database_projects "github.com/YannClodong/selfcloud/selfcloud_backend/database/projects"
	database_users "github.com/YannClodong/selfcloud/selfcloud_backend/database/users"
)

type IUserProjectHabilitationRepository interface {
	GetUserProjects(userID string, filters ...ProjectHabilitationFilter) ([]database_projects.ProjectEntity, error)
	GetProjectUsers(projectID uuid.UUID) ([]database_users.UserEntity, error)
	HabilitateUserToProject(ctx context.Context, userID string, projectID uuid.UUID) ([]database_users.UserEntity, error)
	UnhabilitateUserFromProject(ctx context.Context, userID string, projectID uuid.UUID) ([]database_users.UserEntity, error)
	HasHabilitation(ctx context.Context, userID string, projectID uuid.UUID) (bool, error)
}

type UserProjectHabilitationRepository struct {
	db *gorm.DB
}

type ProjectHabilitationFilter interface {
	Apply(query *gorm.DB) *gorm.DB
}

type SearchProjectHabilitationFilter struct {
	Query string
}

func (f SearchProjectHabilitationFilter) Apply(query *gorm.DB) *gorm.DB {
	return query.Where("project_id IN (SELECT id FROM projects WHERE name LIKE ?)", "%"+f.Query+"%")
}

func NewSearchProjectHabilitationFilter(query string) SearchProjectHabilitationFilter {
	return SearchProjectHabilitationFilter{Query: query}
}

func NewUserProjectHabilitationRepository(db *gorm.DB) *UserProjectHabilitationRepository {
	return &UserProjectHabilitationRepository{db: db}
}

func (r *UserProjectHabilitationRepository) GetUserProjects(userID string, filters ...ProjectHabilitationFilter) ([]database_projects.ProjectEntity, error) {
	var userProjects []UserProjectHabilitationEntity

	query := r.db.Where("user_id = ?", userID).Joins("Project")
	for _, filter := range filters {
		query = filter.Apply(query)
	}
	res := query.Find(&userProjects)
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

func (r *UserProjectHabilitationRepository) HabilitateUserToProject(ctx context.Context, userID string, projectID uuid.UUID) ([]database_users.UserEntity, error) {
	habilitation := UserProjectHabilitationEntity{
		UserID:    userID,
		ProjectID: projectID,
	}
	res := r.db.WithContext(ctx).Create(&habilitation)
	if res.Error != nil {
		pgError, isPgError := res.Error.(*pgconn.PgError)
		if isPgError {
			if pgError.Code == "23503" && pgError.ConstraintName == "fk_user_projects_habilitations_project_id" { // foreign key violation
				return nil, database_errors.ErrProjectNotFound
			}
			if pgError.Code == "23503" && pgError.ConstraintName == "fk_user_projects_habilitations_user_id" { // foreign key violation
				return nil, database_errors.ErrUserNotFound
			}
			if pgError.Code == "23505" && pgError.ConstraintName == "unique_user_project_habilitation" { // unique violation
				return nil, database_errors.ErrDuplicateUserProjectHabilitation
			}
		}
		return nil, res.Error
	}

	return r.GetProjectUsers(projectID)
}

func (r *UserProjectHabilitationRepository) UnhabilitateUserFromProject(ctx context.Context, userID string, projectID uuid.UUID) ([]database_users.UserEntity, error) {
	res := r.db.WithContext(ctx).Where("user_id = ? AND project_id = ?", userID, projectID).Delete(&UserProjectHabilitationEntity{})
	if res.Error != nil {
		return nil, res.Error
	}

	return r.GetProjectUsers(projectID)
}

func (r *UserProjectHabilitationRepository) GetProjectUsers(projectID uuid.UUID) ([]database_users.UserEntity, error) {
	var projectUsers []UserProjectHabilitationEntity

	res := r.db.Where("project_id = ?", projectID).Joins("User").Find(&projectUsers)
	if res.Error != nil {
		return nil, res.Error
	}

	users := make([]database_users.UserEntity, len(projectUsers))
	for i, pu := range projectUsers {
		users[i] = pu.User
	}

	return users, nil
}
