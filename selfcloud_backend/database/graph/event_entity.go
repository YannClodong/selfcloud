package database_graph

import (
	"time"

	"github.com/google/uuid"
)

type GraphEventEntity struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	ProjectID uuid.UUID `gorm:"type:uuid;not null"`

	NodesID []uuid.UUID       `gorm:"type:uuid[];default:'{}'"`
	EdgesID []uuid.UUID       `gorm:"type:uuid[];default:'{}'"`
	Nodes   []GraphNodeEntity `gorm:"foreignKey:ID;references:NodesID"`
	Edges   []GraphEdgeEntity `gorm:"foreignKey:ID;references:EdgesID"`

	DeletedNodesID []uuid.UUID `gorm:"type:uuid[];default:'{}'"`
	DeletedEdgesID []uuid.UUID `gorm:"type:uuid[];default:'{}'"`

	CreatedAt time.Time `gorm:"not null"`
	UpdatedAt time.Time `gorm:"not null"`
}
