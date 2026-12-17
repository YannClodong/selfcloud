package database_graph

import (
	"context"

	database_projects "github.com/YannClodong/selfcloud/selfcloud_backend/database/projects"
	"github.com/google/uuid"

	"time"

	"gorm.io/gorm"
)

type IGraphRepository interface {
	GetGraph(ctx context.Context, projectId uuid.UUID) (*Graph, error)
	CreateEdge(ctx context.Context, projectID uuid.UUID, edge *GraphEdgeEntity) (*GraphEventEntity, error)
	CreateNode(ctx context.Context, node *GraphNodeEntity) (event *GraphEventEntity, resultErr error)
	DeleteNode(ctx context.Context, projectID, nodeID uuid.UUID) (*GraphEventEntity, error)
	DeleteEdge(ctx context.Context, projectID, edgeID uuid.UUID) (*GraphEventEntity, error)
	UpdateNodePosition(ctx context.Context, projectID, nodeID uuid.UUID, positionX, positionY float64) (*GraphEventEntity, error)
	GetEvents(ctx context.Context, projectId uuid.UUID, since time.Time) ([]GraphEventEntity, error)
}

type GraphRepository struct {
	db *gorm.DB
}

func NewGraphRepository(db *gorm.DB) *GraphRepository {
	return &GraphRepository{db: db}
}

type Graph struct {
	Nodes         []*GraphNodeEntity `json:"nodes,omitempty"`
	Edges         []GraphEdgeEntity  `json:"edges,omitempty"`
	LastUpdatedAt time.Time          `json:"last_updated_at,omitempty" gorm:""`
}

var ErrProjectNotFound = gorm.ErrRecordNotFound

func (r *GraphRepository) GetGraph(ctx context.Context, projectId uuid.UUID) (resGraph *Graph, resErr error) {
	tx := r.db.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
		if resErr != nil {
			tx.Rollback()
		} else {
			tx.Commit()
		}
	}()
	prjExists := int64(0)
	res := tx.Where("id = ?", projectId).Model(&database_projects.ProjectEntity{}).Count(&prjExists)
	if res.Error != nil {
		return nil, res.Error
	}
	if prjExists == 0 {
		return nil, ErrProjectNotFound
	}

	nodes := make([]*GraphNodeEntity, 0)
	if err := tx.Where("project_id = ?", projectId).Find(&nodes).Error; err != nil {
		return nil, err
	}

	edges := make([]GraphEdgeEntity, 0)
	err := tx.
		Joins("JOIN graph_nodes s ON s.id = graph_edges.source_id").
		Joins("JOIN graph_nodes t ON t.id = graph_edges.target_id").
		Where("s.project_id = ? AND t.project_id = ?", projectId, projectId).
		Preload("Source").Preload("Target").Find(&edges).Error
	if err != nil {
		return nil, err
	}

	lastUpdatedAt := time.Time{}
	for _, node := range nodes {
		if node.UpdatedAt.After(lastUpdatedAt) {
			lastUpdatedAt = node.UpdatedAt
		}
	}
	for _, edge := range edges {
		if edge.UpdatedAt.After(lastUpdatedAt) {
			lastUpdatedAt = edge.UpdatedAt
		}
	}

	return &Graph{
		Nodes:         nodes,
		Edges:         edges,
		LastUpdatedAt: lastUpdatedAt,
	}, nil
}

func (r *GraphRepository) CreateNode(ctx context.Context, node *GraphNodeEntity) (event *GraphEventEntity, resultErr error) {
	tx := r.db.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
		if resultErr != nil {
			tx.Rollback()
		} else {
			tx.Commit()
		}
	}()

	res := tx.Create(node)
	if res.Error != nil {
		return nil, res.Error
	}

	event = &GraphEventEntity{
		ID:        node.ID,
		ProjectID: node.ProjectID,
		CreatedAt: node.CreatedAt,
		UpdatedAt: node.UpdatedAt,

		NodesID: []uuid.UUID{
			node.ID,
		},
	}
	res = tx.Create(event)
	if res.Error != nil {
		return nil, res.Error
	}
	return event, nil

}

func (r *GraphRepository) CreateEdge(ctx context.Context, projectID uuid.UUID, edge *GraphEdgeEntity) (*GraphEventEntity, error) {
	var event GraphEventEntity
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&GraphNodeEntity{}).Where("project_id = ? AND id IN ?", projectID, []uuid.UUID{edge.SourceID, edge.TargetID}).Count(&count).Error; err != nil {
			return err
		}
		if count != 2 {
			return gorm.ErrRecordNotFound
		}
		if err := tx.Create(edge).Error; err != nil {
			return err
		}
		event = GraphEventEntity{ProjectID: projectID, EdgesID: UUIDArray{edge.ID}}
		if err := tx.Create(&event).Error; err != nil {
			return err
		}
		event.Edges = []GraphEdgeEntity{*edge}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &event, nil
}

func (r *GraphRepository) UpdateNodePosition(ctx context.Context, projectID, nodeID uuid.UUID, positionX, positionY float64) (*GraphEventEntity, error) {
	var event GraphEventEntity
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&GraphNodeEntity{}).Where("id = ? AND project_id = ?", nodeID, projectID).
			Updates(map[string]interface{}{"position_x": positionX, "position_y": positionY})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		var node GraphNodeEntity
		if err := tx.Where("id = ? AND project_id = ?", nodeID, projectID).First(&node).Error; err != nil {
			return err
		}
		event = GraphEventEntity{ProjectID: projectID, NodesID: UUIDArray{nodeID}}
		if err := tx.Create(&event).Error; err != nil {
			return err
		}
		event.Nodes = []GraphNodeEntity{node}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &event, nil
}

func (r *GraphRepository) DeleteNode(ctx context.Context, projectID, nodeID uuid.UUID) (*GraphEventEntity, error) {
	event := GraphEventEntity{ProjectID: projectID, DeletedNodesID: UUIDArray{nodeID}}
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Where("id = ? AND project_id = ?", nodeID, projectID).Delete(&GraphNodeEntity{})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if err := tx.Create(&event).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &event, nil
}

func (r *GraphRepository) DeleteEdge(ctx context.Context, projectID, edgeID uuid.UUID) (*GraphEventEntity, error) {
	event := GraphEventEntity{ProjectID: projectID, DeletedEdgesID: UUIDArray{edgeID}}
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Where("id = ?", edgeID).Delete(&GraphEdgeEntity{})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if err := tx.Create(&event).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &event, nil
}

func (r *GraphRepository) AddEvent(ctx context.Context, event *GraphEventEntity) error {
	return r.db.WithContext(ctx).Create(event).Error
}

func (r *GraphRepository) GetEvents(ctx context.Context, projectId uuid.UUID, since time.Time) ([]GraphEventEntity, error) {
	events := make([]GraphEventEntity, 0)
	prjExists := int64(0)
	res := r.db.WithContext(ctx).Where("id = ?", projectId).Model(&database_projects.ProjectEntity{}).Count(&prjExists)
	if res.Error != nil {
		return nil, res.Error
	}
	if prjExists == 0 {
		return nil, ErrProjectNotFound
	}

	if err := r.db.WithContext(ctx).Where("project_id = ? AND created_at >= ?", projectId, since).Find(&events).Error; err != nil {
		return nil, err
	}
	return events, nil
}
