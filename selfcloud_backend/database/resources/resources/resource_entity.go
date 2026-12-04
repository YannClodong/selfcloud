package database_resources

import (
	"time"

	database_projects "github.com/YannClodong/selfcloud/selfcloud_backend/database/projects"
	"github.com/google/uuid"
)

type ResourceEntity struct {
	ID          uuid.UUID                       `gorm:"primaryKey;type:uuid;default:uuid_generate_v4()"`
	Name        string                          `gorm:"type:varchar(255);not null"`
	Type        string                          `gorm:"type:varchar(255);not null"`
	Description *string                         `gorm:"type:text"`
	ProjectID   uuid.UUID                       `gorm:"type:uuid;not null"`
	Project     database_projects.ProjectEntity `gorm:"foreignKey:ProjectID"`

	CreatedAt time.Time `json:"created_at,omitempty"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

func (ResourceEntity) TableName() string {
	return "resources"
}
