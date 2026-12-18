package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/rbx0o/go-todo-api/internal/core/apperr"
	"github.com/rbx0o/go-todo-api/internal/tasks/transport/handlers"
	"go.uber.org/zap"
)

type httpServer struct {
	handler handlers.HandlerInterface
	server  *http.Server
	logger  *zap.Logger
}

func New(handler handlers.HandlerInterface, logger *zap.Logger) (*httpServer, error) {
	addr := os.Getenv("HTTP_ADDR")
	if strings.TrimSpace(addr) == "" {
		err := fmt.Errorf("%w: HTTP_ADDR", apperr.EnvMustNotBeEmpty)
		return &httpServer{}, err
	}

	server := http.Server{
		Addr:    addr,
		Handler: handler.GetMux(),
	}

	return &httpServer{
		handler: handler,
		server:  &server,
		logger:  logger,
	}, nil
}

func (server *httpServer) Start() <-chan error {
	chErr := make(chan error, 1)

	go func() {
		server.logger.Info("http server started")
		err := server.server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			chErr <- err
		}
		close(chErr)
	}()

	return chErr
}

func (server *httpServer) Stop() error {
	ctx, ctxCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer ctxCancel()

	err := server.server.Shutdown(ctx)
	if err != nil {
		err = fmt.Errorf("failed to stop http server: %w", err)
		return err
	}

	server.logger.Info("http server stopped")
	return nil
}
