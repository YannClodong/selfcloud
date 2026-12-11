package database_graph

import (
	"database/sql/driver"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

type UUIDArray []uuid.UUID

func (values UUIDArray) Value() (driver.Value, error) {
	return pq.Array([]uuid.UUID(values)).Value()
}

func (values *UUIDArray) Scan(src any) error {
	var result []uuid.UUID
	if err := pq.Array(&result).Scan(src); err != nil {
		return err
	}
	*values = result
	return nil
}

type GraphEventEntity struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	ProjectID uuid.UUID `gorm:"type:uuid;not null"`

	NodesID UUIDArray         `gorm:"type:uuid[];default:'{}'"`
	EdgesID UUIDArray         `gorm:"type:uuid[];default:'{}'"`
	Nodes   []GraphNodeEntity `gorm:"foreignKey:ID;references:NodesID"`
	Edges   []GraphEdgeEntity `gorm:"foreignKey:ID;references:EdgesID"`

	DeletedNodesID UUIDArray `gorm:"type:uuid[];default:'{}'"`
	DeletedEdgesID UUIDArray `gorm:"type:uuid[];default:'{}'"`

	CreatedAt time.Time `gorm:"not null"`
	UpdatedAt time.Time `gorm:"not null"`
}

func (GraphEventEntity) TableName() string {
	return "graph_events"
}
