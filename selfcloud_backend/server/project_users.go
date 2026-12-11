package server

import (
	"context"
	"errors"
	"net/http"

	database_errors "github.com/YannClodong/selfcloud/selfcloud_backend/database/errors"
	database_users "github.com/YannClodong/selfcloud/selfcloud_backend/database/users"
	"github.com/YannClodong/selfcloud/selfcloud_backend/server_gen"
)

func mapUser(u database_users.UserEntity) server_gen.ProjectUser {
	return server_gen.ProjectUser{
		ID:   u.ID,
		Name: u.Name,
	}
}

func mapUsers(users []database_users.UserEntity) []server_gen.ProjectUser {
	result := make([]server_gen.ProjectUser, len(users))
	for i, u := range users {
		result[i] = mapUser(u)
	}
	return result
}

func (h *ServerHandler) GetProjectUsers(ctx context.Context, params server_gen.GetProjectUsersParams) (server_gen.GetProjectUsersRes, error) {
	session, err := h.Services.AuthenticationService.GetSessionData(ctx)
	if err != nil {
		return nil, err
	}

	// Check if the user has the required habilitation for the project
	hasHabilitation, err := h.Services.Repositories.UserProjectHabilitationRepository.HasHabilitation(ctx, session.Sub, params.ProjectId)
	if err != nil {
		return nil, err
	}

	// Check if the user has the manage projects scope
	hasProjectsScope := session.HasScope(h.Services.Config.Scopes.ManageProjects)

	// Check permissions
	if !hasHabilitation && !hasProjectsScope {
		return &server_gen.GetProjectUsersNotFound{
			Code:  http.StatusNotFound,
			Error: "Project not found",
		}, nil
	}

	// Retrieve project users
	users, err := h.Services.Repositories.UserProjectHabilitationRepository.GetProjectUsers(params.ProjectId)
	if err != nil {
		if errors.Is(err, database_errors.ErrProjectNotFound) {
			return &server_gen.GetProjectUsersNotFound{
				Code:  http.StatusNotFound,
				Error: "Project not found",
			}, nil
		}
		return nil, err
	}

	// Map users
	var result server_gen.GetProjectUsersOKApplicationJSON
	result = mapUsers(users)

	return &result, nil
}

func (h *ServerHandler) AddUserToProject(ctx context.Context, req *server_gen.AddUserToProjectReq, params server_gen.AddUserToProjectParams) (server_gen.AddUserToProjectRes, error) {
	session, err := h.Services.AuthenticationService.GetSessionData(ctx)
	if err != nil {
		return nil, err
	}

	// Check if the user has the required habilitation for the project
	// Rather the user is not habilitated rather the project really don't exists
	hasHabilitation, err := h.Services.Repositories.UserProjectHabilitationRepository.HasHabilitation(ctx, session.Sub, params.ProjectId)
	if err != nil {
		return nil, err
	}

	// Check if the user has the manage projects scope
	hasProjectsScope := session.HasScope(h.Services.Config.Scopes.ManageProjects)

	// Check permissions
	if !hasHabilitation && !hasProjectsScope {
		return &server_gen.AddUserToProjectNotFound{
			Code:  http.StatusNotFound,
			Error: "Project not found",
		}, nil
	}

	users, err := h.Services.Repositories.UserProjectHabilitationRepository.HabilitateUserToProject(ctx, req.ID, params.ProjectId)
	if err != nil {
		// Project can be not found here, if current user has project scope
		if errors.Is(err, database_errors.ErrProjectNotFound) {
			return &server_gen.AddUserToProjectNotFound{
				Code:  http.StatusNotFound,
				Error: "User or Project not found",
			}, nil
		}
		if errors.Is(err, database_errors.ErrUserNotFound) {
			return &server_gen.AddUserToProjectNotFound{
				Code:  http.StatusNotFound,
				Error: "User not found",
			}, nil
		}
		if errors.Is(err, database_errors.ErrDuplicateUserProjectHabilitation) {
			return &server_gen.AddUserToProjectConflict{
				Code:  http.StatusConflict,
				Error: "Habilitation already exists",
			}, nil
		}
		return nil, err
	}

	var result server_gen.AddUserToProjectOKApplicationJSON
	result = mapUsers(users)

	return &result, nil
}

func (h *ServerHandler) RemoveUserFromProject(ctx context.Context, params server_gen.RemoveUserFromProjectParams) (server_gen.RemoveUserFromProjectRes, error) {
	session, err := h.Services.AuthenticationService.GetSessionData(ctx)
	if err != nil {
		return nil, err
	}

	// Check if the user has the required habilitation for the project
	hasHabilitation, err := h.Services.Repositories.UserProjectHabilitationRepository.HasHabilitation(ctx, session.Sub, params.ProjectId)
	if err != nil {
		return nil, err
	}

	// Check if the user has the manage projects scope
	hasProjectsScope := session.HasScope(h.Services.Config.Scopes.ManageProjects)

	// Check permissions
	if !hasHabilitation && !hasProjectsScope {
		return &server_gen.RemoveUserFromProjectNotFound{
			Code:  http.StatusNotFound,
			Error: "Project not found",
		}, nil
	}

	users, err := h.Services.Repositories.UserProjectHabilitationRepository.UnhabilitateUserFromProject(ctx, params.UserId, params.ProjectId)
	if err != nil {
		// Project can be not found here, if current user has project scope
		if errors.Is(err, database_errors.ErrUserNotFound) {
			return &server_gen.RemoveUserFromProjectNotFound{
				Code:  http.StatusNotFound,
				Error: "User not found",
			}, nil
		}
		if errors.Is(err, database_errors.ErrProjectNotFound) {
			return &server_gen.RemoveUserFromProjectNotFound{
				Code:  http.StatusNotFound,
				Error: "Project not found",
			}, nil
		}
		return nil, err
	}

	var result server_gen.RemoveUserFromProjectOKApplicationJSON
	result = mapUsers(users)

	return &result, nil
}
