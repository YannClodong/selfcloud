package database_graph

import (
	"time"

	"github.com/google/uuid"

	database_resources "github.com/YannClodong/selfcloud/selfcloud_backend/database/resources/resources"
)

type GraphEdgeEntity struct {
	ID uuid.UUID `json:"id,omitempty" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`

	SourceID     uuid.UUID        `json:"source,omitempty" gorm:"type:uuid;not null"`
	Source       *GraphNodeEntity `json:"source_id,omitempty" gorm:"foreignKey:SourceID"`
	SourceHandle string           `json:"source_handle,omitempty" gorm:"type:varchar(255);not null"`

	TargetID     uuid.UUID        `json:"target,omitempty" gorm:"type:uuid;not null"`
	Target       *GraphNodeEntity `json:"target_id,omitempty" gorm:"foreignKey:TargetID"`
	TargetHandle string           `json:"target_handle,omitempty" gorm:"type:varchar(255);not null"`

	ResourceID *uuid.UUID                         `json:"resource_id,omitempty" gorm:"type:uuid"`
	Resource   *database_resources.ResourceEntity `json:"resource,omitempty" gorm:"foreignKey:ResourceID"`

	CreatedAt time.Time `json:"created_at,omitempty" gorm:""`
	UpdatedAt time.Time `json:"updated_at,omitempty" gorm:""`
}

func (GraphEdgeEntity) TableName() string {
	return "graph_edges"
}
