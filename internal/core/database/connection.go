package database

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/rbx0o/go-todo-api/internal/core/apperr"
	"go.uber.org/zap"
)

type DataBase struct {
	Conn   *pgx.Conn
	logger *zap.Logger
}

func CreateConnection(logger *zap.Logger) (*DataBase, error) {
	ctx, ctxCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer ctxCancel()

	connStr := os.Getenv("CONN_STRING")
	if strings.TrimSpace(connStr) == "" {
		err := fmt.Errorf("%w: CONN_STRING", apperr.EnvMustNotBeEmpty)
		return &DataBase{}, err
	}
	conn, err := pgx.Connect(ctx, connStr)

	if err != nil {
		err = fmt.Errorf("failed to connect db: %w", err)
		return &DataBase{}, err
	}

	logger.Info("db connected")

	if err = conn.Ping(ctx); err != nil {
		err = fmt.Errorf("failed to ping db: %w", err)
		return &DataBase{}, err
	}

	return &DataBase{
		Conn:   conn,
		logger: logger,
	}, nil
}

func (db *DataBase) Stop() error {
	ctx, ctxCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer ctxCancel()

	if !db.Conn.IsClosed() {
		err := db.Conn.Close(ctx)
		if err != nil {
			err = fmt.Errorf("failed to close db connection: %w", err)
			return err
		}

		db.logger.Info("db stopped")
		return nil
	} else {
		return apperr.DBConnectionAlreadyClosed
	}
}
