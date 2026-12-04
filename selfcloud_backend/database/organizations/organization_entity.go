package database_organizations

import (
	"time"

	"github.com/google/uuid"
)

type OrganizationEntity struct {
	ID          uuid.UUID `json:"id,omitempty" gorm:"primaryKey,type:uuid;default:uuid_generate_v4()"`
	Name        string    `json:"name,omitempty" gorm:"type:varchar(255);not null"`
	Description *string   `json:"description,omitempty" gorm:"type:text"`

	CreatedAt time.Time `json:"created_at,omitempty"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

func (OrganizationEntity) TableName() string {
	return "organizations"
}
