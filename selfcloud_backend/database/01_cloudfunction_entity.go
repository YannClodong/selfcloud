package database

import "github.com/google/uuid"

type CloudFunctionEntity struct {
	ID          uuid.UUID `json:"id,omitempty" gorm:"primaryKey,type:uuid;default:uuid_generate_v4()"`
	Name        string    `json:"name,omitempty" gorm:"type:varchar(255);not null"`
	Description *string   `json:"description,omitempty" gorm:"type:text"`

	ProjectID uuid.UUID     `json:"project_id,omitempty" gorm:"type:uuid;not null"`
	Project   ProjectEntity `json:"project,omitempty" gorm:"foreignKey:ProjectID"`
}

func (CloudFunctionEntity) TableName() string {
	return "cloud_functions"
}
