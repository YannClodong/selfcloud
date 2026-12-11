package database_graph_test

import (
	"context"
	"errors"
	"testing"

	database_graph "github.com/YannClodong/selfcloud/selfcloud_backend/database/graph"
	"github.com/YannClodong/selfcloud/selfcloud_backend/database/internal/testutils"
	database_resources "github.com/YannClodong/selfcloud/selfcloud_backend/database/resources/resources"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func TestGraphRepository(t *testing.T) {
	db := testutils.TestDB(t)
	org := testutils.CreateOrganization(t, db, "organization")
	project := testutils.CreateProject(t, db, org.ID, "project")
	otherProject := testutils.CreateProject(t, db, org.ID, "other")
	emptyProject := testutils.CreateProject(t, db, org.ID, "empty")
	resource := database_resources.ResourceEntity{Name: "resource", Type: "cloudfunction", ProjectID: project.ID}
	if err := db.Create(&resource).Error; err != nil {
		t.Fatalf("create resource: %v", err)
	}
	nodes := []database_graph.GraphNodeEntity{
		{ProjectID: project.ID, PositionX: 1, PositionY: 2, ResourceID: &resource.ID},
		{ProjectID: project.ID, PositionX: 3, PositionY: 4},
		{ProjectID: project.ID, PositionX: 5, PositionY: 6},
		{ProjectID: otherProject.ID, PositionX: 7, PositionY: 8},
	}
	if err := db.Create(&nodes).Error; err != nil {
		t.Fatalf("create nodes: %v", err)
	}
	for _, node := range nodes {
		if node.ID == uuid.Nil {
			t.Fatal("node ID not generated")
		}
	}
	edges := []database_graph.GraphEdgeEntity{
		{SourceID: nodes[0].ID, TargetID: nodes[1].ID, SourceHandle: "out", TargetHandle: "in"},
		{SourceID: nodes[1].ID, TargetID: nodes[3].ID, SourceHandle: "out", TargetHandle: "in"},
	}
	if err := db.Create(&edges).Error; err != nil {
		t.Fatalf("create edges: %v", err)
	}
	if edges[0].ID == uuid.Nil {
		t.Fatal("edge ID not generated")
	}

	repo := database_graph.NewGraphRepository(db)
	graph, err := repo.GetGraph(t.Context(), project.ID)
	if err != nil {
		t.Fatalf("get graph: %v", err)
	}
	if len(graph.Nodes) != 3 || len(graph.Edges) != 1 {
		t.Fatalf("unexpected project graph: %+v", graph)
	}
	edge := graph.Edges[0]
	if edge.ID != edges[0].ID || edge.Source == nil || edge.Source.ID != nodes[0].ID || edge.Target == nil || edge.Target.ID != nodes[1].ID {
		t.Fatalf("unexpected edge associations: %+v", edge)
	}
	event, err := repo.UpdateNodePosition(t.Context(), project.ID, nodes[1].ID, 0, -42)
	if err != nil || len(event.Nodes) != 1 || event.Nodes[0].PositionX != 0 || event.Nodes[0].PositionY != -42 {
		t.Fatalf("update node position: event=%+v, error=%v", event, err)
	}
	var updated database_graph.GraphNodeEntity
	if err := db.First(&updated, "id = ?", nodes[1].ID).Error; err != nil || updated.PositionX != 0 || updated.PositionY != -42 {
		t.Fatalf("position not persisted: node=%+v, error=%v", updated, err)
	}
	var storedEvent database_graph.GraphEventEntity
	if err := db.First(&storedEvent, "id = ?", event.ID).Error; err != nil || len(storedEvent.NodesID) != 1 || storedEvent.NodesID[0] != nodes[1].ID {
		t.Fatalf("position event not persisted: event=%+v, error=%v", storedEvent, err)
	}
	if _, err := repo.UpdateNodePosition(t.Context(), otherProject.ID, nodes[1].ID, 9, 9); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected cross-project update to fail, got %v", err)
	}
	if err := db.First(&updated, "id = ?", nodes[1].ID).Error; err != nil || updated.PositionX != 0 || updated.PositionY != -42 {
		t.Fatalf("cross-project update changed node: node=%+v, error=%v", updated, err)
	}
	empty, err := repo.GetGraph(t.Context(), emptyProject.ID)
	if err != nil || len(empty.Nodes) != 0 || len(empty.Edges) != 0 {
		t.Fatalf("get empty graph: got %+v, error %v", empty, err)
	}

	if err := db.Delete(&resource).Error; err != nil {
		t.Fatalf("delete resource: %v", err)
	}
	graph, err = repo.GetGraph(t.Context(), project.ID)
	if err != nil || len(graph.Nodes) != 2 || len(graph.Edges) != 0 {
		t.Fatalf("graph after resource cascade: got %+v, error %v", graph, err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := database_graph.NewGraphRepository(db.WithContext(ctx)).GetGraph(ctx, project.ID); err == nil {
		t.Fatal("expected cancelled graph query to return an error")
	}
}
