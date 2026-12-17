package database_graph_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/YannClodong/selfcloud/selfcloud_backend/database"
	database_graph "github.com/YannClodong/selfcloud/selfcloud_backend/database/graph"
	"github.com/YannClodong/selfcloud/selfcloud_backend/database/internal/testutils"
	database_resources "github.com/YannClodong/selfcloud/selfcloud_backend/database/resources/resources"
	database_user_project_habilitations "github.com/YannClodong/selfcloud/selfcloud_backend/database/user_project_habilitations"
	"github.com/YannClodong/selfcloud/selfcloud_backend/server"
	"github.com/YannClodong/selfcloud/selfcloud_backend/server_gen"
	"github.com/YannClodong/selfcloud/selfcloud_backend/services"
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

func TestCreateGraphEdge(t *testing.T) {
	db := testutils.TestDB(t)
	org := testutils.CreateOrganization(t, db, "organization")
	project := testutils.CreateProject(t, db, org.ID, "project")
	otherProject := testutils.CreateProject(t, db, org.ID, "other")
	nodes := []database_graph.GraphNodeEntity{{ProjectID: project.ID}, {ProjectID: project.ID}, {ProjectID: otherProject.ID}}
	if err := db.Create(&nodes).Error; err != nil {
		t.Fatal(err)
	}
	repo := database_graph.NewGraphRepository(db)
	edge := database_graph.GraphEdgeEntity{SourceID: nodes[0].ID, TargetID: nodes[1].ID, SourceHandle: "out-2", TargetHandle: "in-1"}
	event, err := repo.CreateEdge(t.Context(), project.ID, &edge)
	if err != nil {
		t.Fatal(err)
	}
	if edge.ID == uuid.Nil || len(event.Edges) != 1 || event.Edges[0].ID != edge.ID {
		t.Fatalf("unexpected edge event: %+v", event)
	}
	var storedEvent database_graph.GraphEventEntity
	if err := db.First(&storedEvent, "id = ?", event.ID).Error; err != nil || len(storedEvent.EdgesID) != 1 || storedEvent.EdgesID[0] != edge.ID {
		t.Fatalf("edge event not persisted: %+v, %v", storedEvent, err)
	}
	graph, err := repo.GetGraph(t.Context(), project.ID)
	if err != nil || len(graph.Edges) != 1 || graph.Edges[0].SourceHandle != "out-2" || graph.Edges[0].TargetHandle != "in-1" {
		t.Fatalf("edge handles not persisted: %+v, %v", graph, err)
	}
	for _, targetID := range []uuid.UUID{nodes[2].ID, nodes[0].ID, uuid.New()} {
		invalid := database_graph.GraphEdgeEntity{SourceID: nodes[0].ID, TargetID: targetID, SourceHandle: "out-1", TargetHandle: "in-1"}
		if _, err := repo.CreateEdge(t.Context(), project.ID, &invalid); !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Fatalf("expected invalid endpoints to be rejected, got %v", err)
		}
	}
	var edgeCount int64
	if err := db.Model(&database_graph.GraphEdgeEntity{}).Count(&edgeCount).Error; err != nil || edgeCount != 1 {
		t.Fatalf("unexpected edge count %d, error %v", edgeCount, err)
	}
}

type graphTestAuth struct {
	services.IAuthenticationService
}

func (graphTestAuth) GetSessionData(context.Context) (*services.SessionData, error) {
	return &services.SessionData{Sub: "test-user"}, nil
}

type graphTestPermission struct {
	database_user_project_habilitations.IUserProjectHabilitationRepository
}

func (graphTestPermission) HasHabilitation(context.Context, string, uuid.UUID) (bool, error) {
	return true, nil
}

func TestCreateGraphEdgeHTTP(t *testing.T) {
	db := testutils.TestDB(t)
	organization := testutils.CreateOrganization(t, db, "organization")
	project := testutils.CreateProject(t, db, organization.ID, "project")
	nodes := []database_graph.GraphNodeEntity{{ProjectID: project.ID}, {ProjectID: project.ID}}
	if err := db.Create(&nodes).Error; err != nil {
		t.Fatal(err)
	}
	handler := &server.ServerHandler{Services: &services.Services{
		AuthenticationService: graphTestAuth{},
		Repositories: &database.Repositories{
			GraphRepository:                   database_graph.NewGraphRepository(db),
			UserProjectHabilitationRepository: graphTestPermission{},
		},
	}}
	router, err := server_gen.NewServer(handler)
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(map[string]string{
		"source": nodes[0].ID.String(), "sourceHandle": "out-2",
		"target": nodes[1].ID.String(), "targetHandle": "in-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	path := "/api/projects/" + project.ID.String() + "/graph"
	request := httptest.NewRequest(http.MethodPost, path+"/edges", bytes.NewReader(payload))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("create edge: status=%d, body=%s", response.Code, response.Body.String())
	}
	response = httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
	if response.Code != http.StatusOK {
		t.Fatalf("get graph: status=%d, body=%s", response.Code, response.Body.String())
	}
	var graph struct {
		Edges []struct {
			Source       string `json:"source"`
			Target       string `json:"target"`
			SourceHandle string `json:"sourceHandle"`
			TargetHandle string `json:"targetHandle"`
		} `json:"edges"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &graph); err != nil {
		t.Fatal(err)
	}
	if len(graph.Edges) != 1 || graph.Edges[0].Source != nodes[0].ID.String() || graph.Edges[0].Target != nodes[1].ID.String() || graph.Edges[0].SourceHandle != "out-2" || graph.Edges[0].TargetHandle != "in-1" {
		t.Fatalf("unexpected persisted graph: %+v", graph)
	}
}
