package server

import (
	"context"

	"github.com/YannClodong/selfcloud/selfcloud_backend/server_gen"
)

func (h *ServerHandler) ListCloudFunctions(ctx context.Context, params server_gen.ListCloudFunctionsParams) (server_gen.ListCloudFunctionsRes, error) {
	// entities, err := h.Services.Repositories.CloudFunctionRepository.GetAll(context, )
	return nil, nil
}

func (h *ServerHandler) CreateCloudFunction(ctx context.Context, req *server_gen.CreateCloudFunction, params server_gen.CreateCloudFunctionParams) (server_gen.CreateCloudFunctionRes, error) {
	// entity, err := h.Services.Repositories.CloudFunctionRepository.Create(ctx, input)
	return nil, nil
}
