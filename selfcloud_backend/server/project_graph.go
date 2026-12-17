package server

import (
	"context"
	"errors"
	"time"

	database_graph "github.com/YannClodong/selfcloud/selfcloud_backend/database/graph"
	"github.com/YannClodong/selfcloud/selfcloud_backend/server_gen"
	"github.com/YannClodong/selfcloud/selfcloud_backend/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func nodeMapper(node *database_graph.GraphNodeEntity) server_gen.GraphNode {
	return server_gen.GraphNode{
		ID:        node.ID.String(),
		Type:      node.Type,
		PositionX: node.PositionX,
		PositionY: node.PositionY,
		ResourceId: utils.NewOptString(utils.NullCoalescing(node.ResourceID, nil, func(t *uuid.UUID) *string {
			return utils.Ptr(t.String())
		})),
	}
}

func edgeMapper(edge *database_graph.GraphEdgeEntity) server_gen.GraphEdge {
	return server_gen.GraphEdge{
		ID:           edge.ID.String(),
		Source:       edge.SourceID.String(),
		SourceHandle: edge.SourceHandle,
		Target:       edge.TargetID.String(),
		TargetHandle: edge.TargetHandle,
		ResourceId: utils.NewOptString(utils.NullCoalescing(edge.ResourceID, nil, func(u *uuid.UUID) *string {
			return utils.Ptr(u.String())
		})),
	}
}

func eventMapper(event *database_graph.GraphEventEntity) server_gen.GraphEvent {
	return server_gen.GraphEvent{
		Timestamp: int(event.CreatedAt.UnixMilli()),
		Nodes: func() []server_gen.GraphNode {
			nodes := make([]server_gen.GraphNode, len(event.Nodes))
			for i, node := range event.Nodes {
				nodes[i] = nodeMapper(&node)
			}
			return nodes
		}(),
		Edges: func() []server_gen.GraphEdge {
			edges := make([]server_gen.GraphEdge, len(event.Edges))
			for i, edge := range event.Edges {
				edges[i] = edgeMapper(&edge)
			}
			return edges
		}(),
		DeletedEdges: func() []string {
			result := make([]string, len(event.DeletedEdgesID))
			for i, edgeID := range event.DeletedEdgesID {
				result[i] = edgeID.String()
			}
			return result
		}(),
		DeletedNodes: func() []string {
			result := make([]string, len(event.DeletedNodesID))
			for i, nodeID := range event.DeletedNodesID {
				result[i] = nodeID.String()
			}
			return result
		}(),
	}
}

func (h *ServerHandler) CreateGraphNode(ctx context.Context, req *server_gen.CreateGraphNode, params server_gen.CreateGraphNodeParams) (server_gen.CreateGraphNodeRes, error) {
	session, err := h.Services.AuthenticationService.GetSessionData(ctx)
	if err != nil {
		return nil, err
	}

	hasHabilitation, err := h.Services.Repositories.UserProjectHabilitationRepository.HasHabilitation(ctx, session.Sub, params.ProjectId)
	if err != nil {
		return nil, err
	}
	if !hasHabilitation {
		return &server_gen.CreateGraphNodeNotFound{}, nil
	}

	node := database_graph.GraphNodeEntity{
		ProjectID: params.ProjectId,
		PositionX: req.PositionX,
		PositionY: req.PositionY,
		Type:      req.Type,
	}

	event, err := h.Services.Repositories.GraphRepository.CreateNode(ctx, &node)
	if err != nil {
		return nil, err
	}

	return utils.Ptr(eventMapper(event)), nil

}

func (h *ServerHandler) CreateGraphEdge(ctx context.Context, req *server_gen.CreateGraphEdgeReq, params server_gen.CreateGraphEdgeParams) (server_gen.CreateGraphEdgeRes, error) {
	session, err := h.Services.AuthenticationService.GetSessionData(ctx)
	if err != nil {
		return nil, err
	}
	hasHabilitation, err := h.Services.Repositories.UserProjectHabilitationRepository.HasHabilitation(ctx, session.Sub, params.ProjectId)
	if err != nil {
		return nil, err
	}
	if !hasHabilitation {
		return &server_gen.CreateGraphEdgeNotFound{Code: 404, Error: "Project or node not found"}, nil
	}
	edge := database_graph.GraphEdgeEntity{
		SourceID: req.Source, SourceHandle: string(req.SourceHandle),
		TargetID: req.Target, TargetHandle: string(req.TargetHandle),
	}
	event, err := h.Services.Repositories.GraphRepository.CreateEdge(ctx, params.ProjectId, &edge)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &server_gen.CreateGraphEdgeNotFound{Code: 404, Error: "Project or node not found"}, nil
	}
	if err != nil {
		return nil, err
	}
	return utils.Ptr(eventMapper(event)), nil
}

func (h *ServerHandler) UpdateGraphNodePosition(ctx context.Context, req *server_gen.UpdateGraphNodePositionReq, params server_gen.UpdateGraphNodePositionParams) (server_gen.UpdateGraphNodePositionRes, error) {
	session, err := h.Services.AuthenticationService.GetSessionData(ctx)
	if err != nil {
		return nil, err
	}
	hasHabilitation, err := h.Services.Repositories.UserProjectHabilitationRepository.HasHabilitation(ctx, session.Sub, params.ProjectId)
	if err != nil {
		return nil, err
	}
	if !hasHabilitation {
		return &server_gen.UpdateGraphNodePositionNotFound{Code: 404, Error: "Project or node not found"}, nil
	}
	event, err := h.Services.Repositories.GraphRepository.UpdateNodePosition(ctx, params.ProjectId, params.NodeId, req.PositionX, req.PositionY)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &server_gen.UpdateGraphNodePositionNotFound{Code: 404, Error: "Project or node not found"}, nil
	}
	if err != nil {
		return nil, err
	}
	return utils.Ptr(eventMapper(event)), nil
}

func (h *ServerHandler) GetGraph(ctx context.Context, params server_gen.GetGraphParams) (server_gen.GetGraphRes, error) {
	graph, err := h.Services.Repositories.GraphRepository.GetGraph(ctx, params.ProjectId)
	if err != nil {
		if errors.Is(err, database_graph.ErrProjectNotFound) {
			return &server_gen.GetGraphNotFound{Code: 404, Error: "Project not found"}, nil
		}
		return nil, err
	}
	if graph == nil {
		return &server_gen.GetGraphNotFound{Code: 404, Error: "Project not found"}, nil
	}

	return &server_gen.Graph{
		Timestamp: time.Now().UnixMilli(),
		UpdatedAt: graph.LastUpdatedAt.UnixMilli(),
		Nodes: func() []server_gen.GraphNode {
			nodes := make([]server_gen.GraphNode, len(graph.Nodes))
			for i, node := range graph.Nodes {
				nodes[i] = nodeMapper(node)
			}
			return nodes
		}(),
		Edges: func() []server_gen.GraphEdge {
			edges := make([]server_gen.GraphEdge, len(graph.Edges))
			for i, edge := range graph.Edges {
				edges[i] = edgeMapper(&edge)
			}
			return edges
		}(),
	}, nil
}

func (h *ServerHandler) GetGraphEvents(ctx context.Context, params server_gen.GetGraphEventsParams) (server_gen.GetGraphEventsRes, error) {
	events, err := h.Services.Repositories.GraphRepository.GetEvents(ctx, params.ProjectId, params.Since)
	if err != nil {
		if errors.Is(err, database_graph.ErrProjectNotFound) {
			return &server_gen.GetGraphEventsNotFound{Code: 404, Error: "Project not found"}, nil
		}
		return nil, err
	}

	result := make(server_gen.GetGraphEventsOKApplicationJSON, len(events))
	for i, event := range events {
		result[i] = eventMapper(&event)
	}

	return &result, nil
}

func (h *ServerHandler) DeleteGraphNode(ctx context.Context, params server_gen.DeleteGraphNodeParams) (server_gen.DeleteGraphNodeRes, error) {
	session, err := h.Services.AuthenticationService.GetSessionData(ctx)
	if err != nil {
		return nil, err
	}
	hasHabilitation, err := h.Services.Repositories.UserProjectHabilitationRepository.HasHabilitation(ctx, session.Sub, params.ProjectId)
	if err != nil {
		return nil, err
	}
	if !hasHabilitation {
		return &server_gen.DeleteGraphNodeNotFound{Code: 404, Error: "Project or node not found"}, nil
	}
	event, err := h.Services.Repositories.GraphRepository.DeleteNode(ctx, params.ProjectId, params.NodeId)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &server_gen.DeleteGraphNodeNotFound{Code: 404, Error: "Project or node not found"}, nil
	}
	if err != nil {
		return nil, err
	}
	return utils.Ptr(eventMapper(event)), nil
}

func (h *ServerHandler) DeleteGraphEdge(ctx context.Context, params server_gen.DeleteGraphEdgeParams) (server_gen.DeleteGraphEdgeRes, error) {
	session, err := h.Services.AuthenticationService.GetSessionData(ctx)
	if err != nil {
		return nil, err
	}
	hasHabilitation, err := h.Services.Repositories.UserProjectHabilitationRepository.HasHabilitation(ctx, session.Sub, params.ProjectId)
	if err != nil {
		return nil, err
	}
	if !hasHabilitation {
		return &server_gen.DeleteGraphEdgeNotFound{Code: 404, Error: "Project or edge not found"}, nil
	}
	event, err := h.Services.Repositories.GraphRepository.DeleteEdge(ctx, params.ProjectId, params.EdgeId)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &server_gen.DeleteGraphEdgeNotFound{Code: 404, Error: "Project or edge not found"}, nil
	}
	if err != nil {
		return nil, err
	}
	return utils.Ptr(eventMapper(event)), nil
}
