package server

import (
	"context"
	"errors"

	"github.com/YannClodong/selfcloud/selfcloud_backend/database"
	"github.com/YannClodong/selfcloud/selfcloud_backend/server_gen"
	"github.com/YannClodong/selfcloud/selfcloud_backend/utils"
)

func (h *ServerHandler) ListOrganizations(ctx context.Context) (server_gen.ListOrganizationsRes, error) {
	session, err := h.Services.AuthenticationService.GetSessionData(ctx)
	if err != nil {
		return nil, errors.New("user data required")
	}

	if !session.HasScope(h.Services.Config.Scopes.ManageOrganizations) {
		return nil, errors.New("insufficient scope")
	}

	organizations, err := h.Services.Repositories.OrganizationRepository.ListOrganizations(ctx)
	if err != nil {
		return nil, err
	}

	result := make(server_gen.ListOrganizationsOKApplicationJSON, len(organizations))
	for i, organization := range organizations {
		result[i] = server_gen.Organization{
			ID:          organization.ID.String(),
			Name:        organization.Name,
			Description: *utils.NewOptString(organization.Description),
		}
	}

	return &result, nil
}

func (h *ServerHandler) CreateOrganization(ctx context.Context, req *server_gen.CreateOrganization) (server_gen.CreateOrganizationRes, error) {
	session, err := h.Services.AuthenticationService.GetSessionData(ctx)
	if err != nil {
		return nil, errors.New("user data required")
	}

	if !session.HasScope(h.Services.Config.Scopes.ManageOrganizations) {
		return nil, errors.New("insufficient scope")
	}

	organization := &database.OrganizationEntity{
		Name:        req.Name,
		Description: utils.Ptr(req.Description.Value),
	}
	err = h.Services.Repositories.OrganizationRepository.CreateOrganization(ctx, organization)
	if err != nil {
		return nil, err
	}

	result := server_gen.Organization{
		ID:          organization.ID.String(),
		Name:        organization.Name,
		Description: *utils.NewOptString(organization.Description),
	}

	return &result, nil
}
