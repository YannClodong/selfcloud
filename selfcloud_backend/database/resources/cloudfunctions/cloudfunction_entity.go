package database_cloudfunctions

import (
	"time"

	database_resources "github.com/YannClodong/selfcloud/selfcloud_backend/database/resources/resources"
	"github.com/google/uuid"
)

type CloudFunctionEntity struct {
	Name        string  `json:"name,omitempty" gorm:"type:varchar(255);not null"`
	Description *string `json:"description,omitempty" gorm:"type:text"`

	Resource   database_resources.ResourceEntity `json:"resource,omitempty" gorm:"foreignKey:ResourceID"`
	ResourceID uuid.UUID                         `json:"resource_id,omitempty" gorm:"type:uuid;not null;primaryKey"`

	CreatedAt time.Time `json:"created_at,omitempty"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

func (CloudFunctionEntity) TableName() string {
	return "cloud_functions"
}
