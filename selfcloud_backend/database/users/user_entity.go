package database_users

import (
	"time"

	database_organizations "github.com/YannClodong/selfcloud/selfcloud_backend/database/organizations"
	database_projects "github.com/YannClodong/selfcloud/selfcloud_backend/database/projects"
	"github.com/google/uuid"
)

type UserEntity struct {
	ID    string `gorm:"primaryKey"`
	Email string `gorm:"unique;not null"`
	Name  string `gorm:"not null"`

	OrganizationID *uuid.UUID                                 `gorm:""`
	Organization   *database_organizations.OrganizationEntity `gorm:"foreignKey:OrganizationID"`

	Projects []UserProjectHabilitationEntity `gorm:"foreignKey:UserID"`

	CreatedAt time.Time `json:"created_at,omitempty"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

func (u *UserEntity) TableName() string {
	return "users"
}

// Both sides of the association live in this package to avoid an import cycle.
type UserProjectHabilitationEntity struct {
	UserID       string    `gorm:"column:user_id;primaryKey"`
	ProjectID    uuid.UUID `gorm:"column:project_id;primaryKey"`
	Habilitation string    `gorm:"column:habilitation;not null"`

	Project database_projects.ProjectEntity `gorm:"foreignKey:ProjectID;references:ID"`
	User    UserEntity                      `gorm:"foreignKey:UserID;references:ID"`

	CreatedAt time.Time `json:"created_at,omitempty"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

func (u *UserProjectHabilitationEntity) TableName() string {
	return "user_projects_habilitations"
}
