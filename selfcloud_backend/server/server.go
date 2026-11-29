package server

import (
	"github.com/YannClodong/selfcloud/selfcloud_backend/server_gen"
	"github.com/YannClodong/selfcloud/selfcloud_backend/services"
)

type ServerHandler struct {
	Services *services.Services
}

var _ server_gen.Handler = (*ServerHandler)(nil)
