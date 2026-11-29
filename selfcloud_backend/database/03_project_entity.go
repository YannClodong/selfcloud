package database

import "github.com/google/uuid"

type ProjectEntity struct {
	ID          uuid.UUID `json:"id" gorm:"primaryKey;type:uuid;default:uuid_generate_v4()"`
	Name        string    `json:"name" gorm:"type:varchar(255);not null"`
	Description *string   `json:"description" gorm:"type:text"`

	OrganizationID uuid.UUID          `json:"organization_id" gorm:"type:uuid;not null"`
	Organization   OrganizationEntity `gorm:"foreignKey:OrganizationID"`
}

func (ProjectEntity) TableName() string {
	return "projects"
}
