package selfcloud_backend

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strconv"

	"github.com/YannClodong/selfcloud/selfcloud_backend/config"
	"github.com/YannClodong/selfcloud/selfcloud_backend/database"
	"github.com/YannClodong/selfcloud/selfcloud_backend/server"
	"github.com/YannClodong/selfcloud/selfcloud_backend/server_gen"
	"github.com/YannClodong/selfcloud/selfcloud_backend/services"
)

func Run(ctx context.Context) error {
	// Load configuration
	cfg, err := config.GetConfig(ctx)
	if err != nil {
		return err
	}

	// Setup logger
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{}))

	// Initialize database repositories
	respositories, err := database.GetRepositories(cfg)
	if err != nil {
		return err
	}

	// Building service collection
	services, err := services.NewServices(ctx, logger, cfg, respositories)
	if err != nil {
		return err
	}

	// Serve HTTP server
	handler := &server.ServerHandler{
		Services: services,
	}

	var server http.Handler
	server, err = server_gen.NewServer(
		handler,
	)
	if err != nil {
		return err
	}

	// Apply middlewares
	server = services.AuthenticationService.Middleware(server)
	server = services.FrontendService.Middleware(server)
	server = CorsMiddleware(server)

	// Terminate TLS at a trusted local reverse proxy before exposing the API.
	address := net.JoinHostPort(cfg.ListenHost, strconv.Itoa(cfg.Port))
	logger.Info("Starting server", "address", address)
	err = http.ListenAndServe(address, server)
	if err != nil {
		return err
	}

	return nil
}
