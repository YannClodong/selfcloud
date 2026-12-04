package database_projects

import (
	"time"

	database_organizations "github.com/YannClodong/selfcloud/selfcloud_backend/database/organizations"
	"github.com/google/uuid"
)

type ProjectEntity struct {
	ID          uuid.UUID `json:"id" gorm:"primaryKey;type:uuid;default:uuid_generate_v4()"`
	Name        string    `json:"name" gorm:"type:varchar(255);not null"`
	Description *string   `json:"description" gorm:"type:text"`

	OrganizationID uuid.UUID                                 `json:"organization_id" gorm:"type:uuid;not null"`
	Organization   database_organizations.OrganizationEntity `gorm:"foreignKey:OrganizationID"`

	CreatedAt time.Time `json:"created_at,omitempty"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

func (ProjectEntity) TableName() string {
	return "projects"
}
