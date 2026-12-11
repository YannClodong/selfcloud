package server

import (
	"context"

	database_organizations "github.com/YannClodong/selfcloud/selfcloud_backend/database/organizations"
	"github.com/YannClodong/selfcloud/selfcloud_backend/server_gen"
	"github.com/YannClodong/selfcloud/selfcloud_backend/services"
	"github.com/YannClodong/selfcloud/selfcloud_backend/utils"
)

func (h *ServerHandler) ListOrganizations(ctx context.Context, params server_gen.ListOrganizationsParams) (server_gen.ListOrganizationsRes, error) {
	hasScope, err := services.EnsureScopes(ctx, h.Services.AuthenticationService, h.Services.Config.Scopes.ManageOrganizations)
	if err != nil {
		return nil, err
	}
	if !hasScope {
		return &server_gen.SelfcloudError{Code: 403, Error: "not habilitated to manage organizations"}, nil
	}

	filters := []database_organizations.OrganizationFilter{}
	if params.Q.Set {
		filters = append(filters, database_organizations.SearchOrganization(params.Q.Value))
	}

	organizations, err := h.Services.Repositories.OrganizationRepository.ListOrganizations(ctx, filters...)
	if err != nil {
		return &server_gen.SelfcloudError{Code: 500, Error: "internal server error"}, nil
	}

	result := make(server_gen.ListOrganizationsOKApplicationJSON, len(organizations))
	for i, organization := range organizations {
		result[i] = server_gen.Organization{
			ID:          organization.ID.String(),
			Name:        organization.Name,
			Description: utils.NewOptString(organization.Description),
		}
	}

	return &result, nil
}

func (h *ServerHandler) CreateOrganization(ctx context.Context, req *server_gen.CreateOrganization) (server_gen.CreateOrganizationRes, error) {
	hasScope, err := services.EnsureScopes(ctx, h.Services.AuthenticationService, h.Services.Config.Scopes.ManageOrganizations)
	if err != nil {
		return nil, err
	}
	if !hasScope {
		return &server_gen.CreateOrganizationForbidden{Code: 403, Error: "not habilitated to manage organizations"}, nil
	}

	organization := &database_organizations.OrganizationEntity{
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
		Description: utils.NewOptString(organization.Description),
	}

	return &result, nil
}

func (h *ServerHandler) GetOrganizationById(ctx context.Context, params server_gen.GetOrganizationByIdParams) (server_gen.GetOrganizationByIdRes, error) {
	hasScope, err := services.EnsureScopes(ctx, h.Services.AuthenticationService, h.Services.Config.Scopes.ManageOrganizations)
	if err != nil {
		return nil, err
	}
	if !hasScope {
		return &server_gen.GetOrganizationByIdForbidden{Code: 403, Error: "not habilitated to manage organizations"}, nil
	}

	organization, err := h.Services.Repositories.OrganizationRepository.GetOrganizationById(ctx, params.OrgId)
	if err != nil {
		return &server_gen.GetOrganizationByIdNotFound{Code: 404, Error: "organization not found"}, nil
	}

	result := server_gen.Organization{
		ID:          organization.ID.String(),
		Name:        organization.Name,
		Description: utils.NewOptString(organization.Description),
	}

	return &result, nil
}
