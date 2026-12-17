package server

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/YannClodong/selfcloud/selfcloud_backend/database"
	database_graph "github.com/YannClodong/selfcloud/selfcloud_backend/database/graph"
	database_user_project_habilitations "github.com/YannClodong/selfcloud/selfcloud_backend/database/user_project_habilitations"
	"github.com/YannClodong/selfcloud/selfcloud_backend/server_gen"
	"github.com/YannClodong/selfcloud/selfcloud_backend/services"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type positionTestAuth struct {
	services.IAuthenticationService
	err error
}

func (auth positionTestAuth) GetSessionData(context.Context) (*services.SessionData, error) {
	if auth.err != nil {
		return nil, auth.err
	}
	return &services.SessionData{Sub: "user"}, nil
}

type positionTestHabilitation struct {
	database_user_project_habilitations.IUserProjectHabilitationRepository
	allowed bool
	err     error
}

func (habilitation positionTestHabilitation) HasHabilitation(_ context.Context, userID string, projectID uuid.UUID) (bool, error) {
	return habilitation.allowed && userID == "user" && projectID != uuid.Nil, habilitation.err
}

type positionTestGraph struct {
	database_graph.IGraphRepository
	called    bool
	projectID uuid.UUID
	nodeID    uuid.UUID
	positionX float64
	positionY float64
	err       error
}

func (graph *positionTestGraph) UpdateNodePosition(_ context.Context, projectID, nodeID uuid.UUID, positionX, positionY float64) (*database_graph.GraphEventEntity, error) {
	graph.called = true
	graph.projectID, graph.nodeID = projectID, nodeID
	graph.positionX, graph.positionY = positionX, positionY
	if graph.err != nil {
		return nil, graph.err
	}
	return &database_graph.GraphEventEntity{
		CreatedAt: time.Now(),
		Nodes: []database_graph.GraphNodeEntity{{
			ID: nodeID, ProjectID: projectID, PositionX: positionX, PositionY: positionY,
		}},
	}, nil
}

func TestUpdateGraphNodePosition(t *testing.T) {
	projectID, nodeID := uuid.New(), uuid.New()
	authError := errors.New("authentication error")
	permissionError := errors.New("permission error")
	databaseError := errors.New("database error")
	tests := []struct {
		name          string
		authError     error
		allowed       bool
		permissionErr error
		graphError    error
		wantError     error
		wantNotFound  bool
		wantCalled    bool
	}{
		{name: "unauthenticated", authError: authError, wantError: authError},
		{name: "permission error", permissionErr: permissionError, wantError: permissionError},
		{name: "not authorized", wantNotFound: true},
		{name: "node missing", allowed: true, graphError: gorm.ErrRecordNotFound, wantNotFound: true, wantCalled: true},
		{name: "database error", allowed: true, graphError: databaseError, wantError: databaseError, wantCalled: true},
		{name: "success", allowed: true, wantCalled: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			graph := &positionTestGraph{err: test.graphError}
			handler := ServerHandler{Services: &services.Services{
				AuthenticationService: positionTestAuth{err: test.authError},
				Repositories: &database.Repositories{
					UserProjectHabilitationRepository: positionTestHabilitation{allowed: test.allowed, err: test.permissionErr},
					GraphRepository:                   graph,
				},
			}}
			response, err := handler.UpdateGraphNodePosition(t.Context(), &server_gen.UpdateGraphNodePositionReq{PositionX: 0, PositionY: -10}, server_gen.UpdateGraphNodePositionParams{ProjectId: projectID, NodeId: nodeID})
			if !errors.Is(err, test.wantError) {
				t.Fatalf("got error %v, want %v", err, test.wantError)
			}
			if graph.called != test.wantCalled {
				t.Fatalf("repository called = %t, want %t", graph.called, test.wantCalled)
			}
			if test.wantCalled && (graph.projectID != projectID || graph.nodeID != nodeID || graph.positionX != 0 || graph.positionY != -10) {
				t.Fatalf("unexpected repository arguments: %+v", graph)
			}
			if test.wantNotFound {
				if _, ok := response.(*server_gen.UpdateGraphNodePositionNotFound); !ok {
					t.Fatalf("expected not found response, got %T", response)
				}
			} else if test.wantError == nil {
				event, ok := response.(*server_gen.GraphEvent)
				if !ok || len(event.Nodes) != 1 || event.Nodes[0].ID != nodeID.String() || event.Nodes[0].PositionY != -10 {
					t.Fatalf("unexpected success response: %+v", response)
				}
			}
		})
	}
}

type edgeTestGraph struct {
	database_graph.IGraphRepository
	called    bool
	projectID uuid.UUID
	edge      database_graph.GraphEdgeEntity
	err       error
}

func (graph *edgeTestGraph) CreateEdge(_ context.Context, projectID uuid.UUID, edge *database_graph.GraphEdgeEntity) (*database_graph.GraphEventEntity, error) {
	graph.called = true
	graph.projectID, graph.edge = projectID, *edge
	if graph.err != nil {
		return nil, graph.err
	}
	return &database_graph.GraphEventEntity{CreatedAt: time.Now(), Edges: []database_graph.GraphEdgeEntity{*edge}}, nil
}

func TestCreateGraphEdge(t *testing.T) {
	projectID, sourceID, targetID := uuid.New(), uuid.New(), uuid.New()
	authError := errors.New("authentication error")
	permissionError := errors.New("permission error")
	databaseError := errors.New("database error")
	tests := []struct {
		name          string
		authError     error
		allowed       bool
		permissionErr error
		graphError    error
		wantError     error
		wantNotFound  bool
		wantCalled    bool
	}{
		{name: "unauthenticated", authError: authError, wantError: authError},
		{name: "permission error", permissionErr: permissionError, wantError: permissionError},
		{name: "not authorized", wantNotFound: true},
		{name: "node missing", allowed: true, graphError: gorm.ErrRecordNotFound, wantNotFound: true, wantCalled: true},
		{name: "database error", allowed: true, graphError: databaseError, wantError: databaseError, wantCalled: true},
		{name: "success", allowed: true, wantCalled: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			graph := &edgeTestGraph{err: test.graphError}
			handler := ServerHandler{Services: &services.Services{
				AuthenticationService: positionTestAuth{err: test.authError},
				Repositories: &database.Repositories{
					UserProjectHabilitationRepository: positionTestHabilitation{allowed: test.allowed, err: test.permissionErr},
					GraphRepository:                   graph,
				},
			}}
			request := &server_gen.CreateGraphEdgeReq{Source: sourceID, SourceHandle: server_gen.CreateGraphEdgeReqSourceHandleOut2, Target: targetID, TargetHandle: server_gen.CreateGraphEdgeReqTargetHandleIn1}
			response, err := handler.CreateGraphEdge(t.Context(), request, server_gen.CreateGraphEdgeParams{ProjectId: projectID})
			if !errors.Is(err, test.wantError) || graph.called != test.wantCalled {
				t.Fatalf("error=%v, repository called=%t", err, graph.called)
			}
			if test.wantCalled && (graph.projectID != projectID || graph.edge.SourceID != sourceID || graph.edge.TargetID != targetID || graph.edge.SourceHandle != "out-2" || graph.edge.TargetHandle != "in-1") {
				t.Fatalf("unexpected edge arguments: %+v", graph)
			}
			if test.wantNotFound {
				if _, ok := response.(*server_gen.CreateGraphEdgeNotFound); !ok {
					t.Fatalf("expected not found response, got %T", response)
				}
			} else if test.wantError == nil {
				event, ok := response.(*server_gen.GraphEvent)
				if !ok || len(event.Edges) != 1 || event.Edges[0].SourceHandle != "out-2" || event.Edges[0].TargetHandle != "in-1" {
					t.Fatalf("unexpected success response: %+v", response)
				}
			}
		})
	}
}
