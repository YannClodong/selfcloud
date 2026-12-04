package database_graph

import (
	"time"

	database_projects "github.com/YannClodong/selfcloud/selfcloud_backend/database/projects"
	database_resources "github.com/YannClodong/selfcloud/selfcloud_backend/database/resources/resources"
	"github.com/google/uuid"
)

type GraphNodeEntity struct {
	ID        uuid.UUID `json:"id,omitempty" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	PositionX float64   `json:"position_x,omitempty" gorm:"type:float;not null"`
	PositionY float64   `json:"position_y,omitempty" gorm:"type:float;not null"`
	Type      string    `json:"type,omitempty" gorm:"type:varchar(255);not null"`

	ResourceID *uuid.UUID                         `json:"resource_id,omitempty" gorm:"type:uuid"`
	Resource   *database_resources.ResourceEntity `json:"resource,omitempty" gorm:"foreignKey:ResourceID"`

	ProjectID uuid.UUID                        `json:"project_id,omitempty" gorm:"type:uuid;not null"`
	Project   *database_projects.ProjectEntity `json:"project,omitempty" gorm:"foreignKey:ProjectID"`

	CreatedAt time.Time `json:"created_at,omitempty" gorm:""`
	UpdatedAt time.Time `json:"updated_at,omitempty" gorm:""`
}

func (GraphNodeEntity) TableName() string {
	return "graph_nodes"
}
