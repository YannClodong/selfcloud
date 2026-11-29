package server

import (
	"context"
	"errors"

	"github.com/YannClodong/selfcloud/selfcloud_backend/database"
	"github.com/YannClodong/selfcloud/selfcloud_backend/server_gen"
	"github.com/YannClodong/selfcloud/selfcloud_backend/utils"
)

const PROJECT_LOGGER_KEY = "project"

func (h *ServerHandler) ListProjects(ctx context.Context, params server_gen.ListProjectsParams) (server_gen.ListProjectsRes, error) {
	logger := h.Services.Logger.WithGroup(PROJECT_LOGGER_KEY)
	// Retrieve session data
	session, err := h.Services.AuthenticationService.GetSessionData(ctx)
	if err != nil {
		logger.Error("user reached protected route without user data")
		return nil, errors.New("user data required")
	}

	// Retrieve projects
	var projects []database.ProjectEntity
	if params.All.Set && params.All.Value {
		if !session.HasScope(h.Services.Config.Scopes.ManageProjects) {
			return nil, errors.New("insufficient scope")
		}
		projects, err = h.Services.Repositories.ProjectRepository.ListProjects(ctx)
	} else {
		projects, err = h.Services.Repositories.UserProjectHabilitationRepository.GetUserProjects(session.Sub)
	}
	if err != nil {
		return nil, err
	}

	// Format output
	result := make(server_gen.ListProjectsOKApplicationJSON, len(projects))
	for i, project := range projects {
		result[i] = server_gen.Project{
			ID:          project.ID.String(),
			Name:        project.Name,
			Description: *utils.NewOptString(project.Description),
		}
	}

	return &result, nil
}

func (h *ServerHandler) CreateProject(ctx context.Context, req *server_gen.CreateProject) (server_gen.CreateProjectRes, error) {
	authData, err := h.Services.AuthenticationService.GetSessionData(ctx)
	if err != nil {
		return nil, errors.New("user data required")
	}
	if !authData.HasScope(h.Services.Config.Scopes.ManageProjects) {
		return nil, errors.New("insufficient scope")
	}

	// Create project in the database
	project := database.ProjectEntity{
		Name:        req.Name,
		Description: utils.Ptr(req.Description.Value),
	}
	err = h.Services.Repositories.ProjectRepository.CreateProject(ctx, &project)
	if err != nil {
		return nil, err
	}

	return &server_gen.Project{
		ID:          project.ID.String(),
		Name:        project.Name,
		Description: *utils.NewOptString(project.Description),
	}, nil
}
