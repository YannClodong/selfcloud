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

	var httpServer http.Handler
	httpServer, err = server_gen.NewServer(
		handler,
		server_gen.WithErrorHandler(server.ServerErrorHandler),
	)
	if err != nil {
		return err
	}

	// Apply middlewares
	httpServer = services.AuthenticationService.Middleware(httpServer)
	httpServer = services.FrontendService.Middleware(httpServer)
	httpServer = CorsMiddleware(httpServer, cfg.CorsAllowedOrigins...)

	// Terminate TLS at a trusted local reverse proxy before exposing the API.
	address := net.JoinHostPort(cfg.ListenHost, strconv.Itoa(cfg.Port))
	logger.Info("Starting server", "address", address)
	err = http.ListenAndServe(address, httpServer)
	if err != nil {
		return err
	}

	return nil
}
