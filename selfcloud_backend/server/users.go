package server

import (
	"context"
	"errors"

	database_users "github.com/YannClodong/selfcloud/selfcloud_backend/database/users"
	"github.com/YannClodong/selfcloud/selfcloud_backend/server_gen"
	"gorm.io/gorm"
)

func (s *ServerHandler) ListUsers(ctx context.Context, params server_gen.ListUsersParams) (server_gen.ListUsersRes, error) {
	session, err := s.Services.AuthenticationService.GetSessionData(ctx)
	if err != nil {
		return nil, err
	}
	if !session.HasScope(s.Services.Config.Scopes.ManageUsers) {
		return &server_gen.SelfcloudError{Code: 403, Error: "not habilitated to manage users"}, nil
	}

	filters := []database_users.UserFilter{}
	if params.HasOrg.Set {
		if params.HasOrg.Value {
			filters = append(filters, database_users.UserWithOrganization())
		} else {
			filters = append(filters, database_users.UserWithoutOrganization())
		}
	}
	if params.Q.Set {
		filters = append(filters, database_users.SearchUser(params.Q.Value))
	}

	users, err := s.Services.Repositories.UserRepository.ListUsers(ctx, filters...)
	if err != nil {
		return nil, err
	}

	result := make(server_gen.ListUsersOKApplicationJSON, len(users))
	for i, user := range users {
		result[i] = server_gen.User{
			ID:    user.ID,
			Name:  user.Name,
			Email: user.Email,
		}
	}

	return &result, nil
}

func (s *ServerHandler) GetUserById(ctx context.Context, params server_gen.GetUserByIdParams) (server_gen.GetUserByIdRes, error) {
	session, err := s.Services.AuthenticationService.GetSessionData(ctx)
	if err != nil {
		return nil, err
	}
	if session.Sub != params.UserId && !session.HasScope(s.Services.Config.Scopes.ManageUsers) {
		return &server_gen.GetUserByIdForbidden{Code: 403, Error: "not habilitated to manage users"}, nil
	}

	user, err := s.Services.Repositories.UserRepository.GetByID(ctx, params.UserId)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return &server_gen.GetUserByIdNotFound{Code: 404, Error: "user not found"}, nil
	}

	return &server_gen.User{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
	}, nil
}

func (s *ServerHandler) GetUserOrganization(ctx context.Context, params server_gen.GetUserOrganizationParams) (server_gen.GetUserOrganizationRes, error) {
	session, err := s.Services.AuthenticationService.GetSessionData(ctx)
	if err != nil {
		return nil, err
	}
	if session.Sub != params.UserId && !session.HasScope(s.Services.Config.Scopes.ManageUsers) {
		return &server_gen.GetUserOrganizationForbidden{Code: 403, Error: "not habilitated to manage users"}, nil
	}
	organization, err := s.Services.Repositories.UserRepository.GetUserOrganization(ctx, params.UserId)
	if err != nil {
		return nil, err
	}

	if organization == nil {
		return &server_gen.GetUserOrganizationNotFound{Code: 404, Error: "organization not found"}, nil
	}

	return &server_gen.Organization{
		ID:   organization.ID.String(),
		Name: organization.Name,
	}, nil
}

func (s *ServerHandler) SetUserOrganization(ctx context.Context, body *server_gen.SetUserOrganization, params server_gen.SetUserOrganizationParams) (server_gen.SetUserOrganizationRes, error) {
	session, err := s.Services.AuthenticationService.GetSessionData(ctx)
	if err != nil {
		return nil, err
	}
	if !session.HasScope(s.Services.Config.Scopes.ManageUsers) {
		return &server_gen.SetUserOrganizationForbidden{Code: 403, Error: "not habilitated to manage users"}, nil
	}

	organization, err := s.Services.Repositories.UserRepository.SetUserOrganization(ctx, params.UserId, &body.Organization)
	if err != nil {
		if errors.Is(err, gorm.ErrForeignKeyViolated) {
			return &server_gen.SetUserOrganizationNotFound{Code: 404, Error: "organization not found"}, nil
		}
		return nil, err
	}
	if organization == nil {
		return &server_gen.SetUserOrganizationNotFound{Code: 404, Error: "organization not found"}, nil
	}

	return &server_gen.Organization{
		ID:   organization.ID.String(),
		Name: organization.Name,
	}, nil
}
