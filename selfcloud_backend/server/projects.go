package server

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	database_errors "github.com/YannClodong/selfcloud/selfcloud_backend/database/errors"
	database_projects "github.com/YannClodong/selfcloud/selfcloud_backend/database/projects"
	database_user_project_habilitations "github.com/YannClodong/selfcloud/selfcloud_backend/database/user_project_habilitations"
	"github.com/YannClodong/selfcloud/selfcloud_backend/server_gen"
	"github.com/YannClodong/selfcloud/selfcloud_backend/services"
	"github.com/YannClodong/selfcloud/selfcloud_backend/utils"
)

const PROJECT_LOGGER_KEY = "project"

func (h *ServerHandler) ListProjects(ctx context.Context, params server_gen.ListProjectsParams) (server_gen.ListProjectsRes, error) {
	// Retrieve projects
	var err error
	var projects []database_projects.ProjectEntity

	var projectFilters []database_projects.ProjectFilter
	var projectHabilitationFilters []database_user_project_habilitations.ProjectHabilitationFilter
	if params.Q.Set {
		projectFilters = append(projectFilters, database_projects.NewSearchProjectFilter(params.Q.Value))
		projectHabilitationFilters = append(projectHabilitationFilters, database_user_project_habilitations.NewSearchProjectHabilitationFilter(params.Q.Value))
	}

	if params.All.Set && params.All.Value {
		var hasScope bool
		hasScope, err = services.EnsureScopes(ctx, h.Services.AuthenticationService, h.Services.Config.Scopes.ManageProjects)
		if err != nil {
			return nil, err
		}
		if !hasScope {
			return &server_gen.SelfcloudError{Code: 403, Error: "not habilitated to manage projects"}, nil
		}
		projects, err = h.Services.Repositories.ProjectRepository.ListProjects(ctx, projectFilters...)
	} else {
		var session *services.SessionData
		session, err = h.Services.AuthenticationService.GetSessionData(ctx)
		if err != nil {
			return nil, err
		}
		projects, err = h.Services.Repositories.UserProjectHabilitationRepository.GetUserProjects(session.Sub, projectHabilitationFilters...)
	}
	if err != nil {
		return nil, err
	}

	// Format output
	result := make(server_gen.ListProjectsOKApplicationJSON, len(projects))
	for i, project := range projects {
		result[i] = server_gen.Project{
			ID:             project.ID.String(),
			Name:           project.Name,
			Description:    utils.NewOptString(project.Description),
			OrganizationId: project.OrganizationID.String(),
		}
	}

	return &result, nil
}

func (h *ServerHandler) CreateProject(ctx context.Context, req *server_gen.CreateProject) (server_gen.CreateProjectRes, error) {
	hasScope, err := services.EnsureScopes(ctx, h.Services.AuthenticationService, h.Services.Config.Scopes.ManageProjects)
	if err != nil {
		return nil, err
	}
	if !hasScope {
		return &server_gen.CreateProjectForbidden{Code: 403, Error: "not habilitated to manage projects"}, nil
	}

	orgId, err := uuid.Parse(req.OrganizationId)
	if err != nil {
		return nil, errors.New("invalid organization ID")
	}

	// Create project in the database
	project := database_projects.ProjectEntity{
		Name:           req.Name,
		Description:    utils.Ptr(req.Description.Value),
		OrganizationID: orgId,
	}
	err = h.Services.Repositories.ProjectRepository.CreateProject(ctx, &project)
	if err != nil {
		if errors.Is(err, database_errors.ErrDuplicateProjectName) {
			return &server_gen.CreateProjectConflict{Code: 409, Error: "project already exists with the same name within the organization"}, nil
		}
		return nil, err
	}

	return &server_gen.Project{
		ID:             project.ID.String(),
		Name:           project.Name,
		Description:    utils.NewOptString(project.Description),
		OrganizationId: project.OrganizationID.String(),
	}, nil
}

func (h *ServerHandler) GetProjectById(ctx context.Context, params server_gen.GetProjectByIdParams) (server_gen.GetProjectByIdRes, error) {
	project, err := h.Services.Repositories.ProjectRepository.GetProjectById(ctx, params.ProjectId, database_projects.GetProjectByIdOptions{})
	if err != nil {
		return nil, err
	}

	session, err := h.Services.AuthenticationService.GetSessionData(ctx)
	if err != nil {
		return nil, err
	}

	if session.OrganizationID != nil && project.OrganizationID.String() == *session.OrganizationID {

	} else {
		var hasScope bool
		hasScope, err = services.EnsureScopes(ctx, h.Services.AuthenticationService, h.Services.Config.Scopes.ManageProjects)
		if err != nil {
			return nil, err
		}
		if !hasScope {
			return &server_gen.GetProjectByIdForbidden{Code: 403, Error: "not habilitated to manage projects"}, nil
		}
	}

	return &server_gen.Project{
		ID:             project.ID.String(),
		Name:           project.Name,
		Description:    utils.NewOptString(project.Description),
		OrganizationId: project.OrganizationID.String(),
	}, nil
}

func (h *ServerHandler) DeleteProject(ctx context.Context, params server_gen.DeleteProjectParams) (server_gen.DeleteProjectRes, error) {
	hasScope, err := services.EnsureScopes(ctx, h.Services.AuthenticationService, h.Services.Config.Scopes.ManageProjects)
	if err != nil {
		return nil, err
	}
	if !hasScope {
		return &server_gen.DeleteProjectForbidden{Code: 403, Error: "not habilitated to manage projects"}, nil
	}

	err = h.Services.Repositories.ProjectRepository.DeleteProject(ctx, params.ProjectId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &server_gen.DeleteProjectNotFound{}, nil
		}
		return nil, err
	}

	return &server_gen.DeleteProjectNoContent{}, nil
}
