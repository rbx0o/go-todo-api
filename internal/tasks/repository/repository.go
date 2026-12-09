package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/rbx0o/go-todo-api/internal/core/database"
	"github.com/rbx0o/go-todo-api/internal/core/domain"
	"go.uber.org/zap"
)

type TaskRepoInterface interface {
	GetAll(context.Context) (map[int64]domain.Task, error)
	TaskIsDone(ctx context.Context, id int64) (bool, error)
	CompleteTask(ctx context.Context, taskId int64) (*domain.Task, error)
	UncompleteTask(ctx context.Context, taskId int64) (*domain.Task, error)
}

type taskRepo struct {
	DB     *database.DataBase
	logger *zap.Logger
}

func NewTaskRepo(db *database.DataBase, logger *zap.Logger) *taskRepo {
	return &taskRepo{
		DB:     db,
		logger: logger,
	}
}

func (repo *taskRepo) GetAll(ctx context.Context) (map[int64]domain.Task, error) {
	sqlQuery := `
	SELECT id, name, description, created_time, is_done, finished_time
	FROM public.tasks
	`

	rows, err := repo.DB.Conn.Query(ctx, sqlQuery)
	if err != nil {
		repo.logger.Error(
			"SQL query error",
			zap.Error(err),
		)
		return nil, err
	}
	defer rows.Close()

	tasks := make(map[int64]domain.Task, 0)

	for rows.Next() {
		var (
			id           int64
			name         string
			description  string
			createdTime  time.Time
			isDone       bool
			finishedTime *time.Time
		)
		rows.Scan(&id, &name, &description, &createdTime, &isDone, &finishedTime)
		task := domain.NewTask(
			id,
			name,
			description,
			createdTime,
			isDone,
			finishedTime,
		)
		tasks[id] = *task
	}

	if err := rows.Err(); err != nil {
		repo.logger.Error(
			"SQL query error",
			zap.Error(err),
		)
		return nil, err
	}

	return tasks, nil
}

func (repo *taskRepo) TaskIsDone(ctx context.Context, id int64) (bool, error) {
	sqlQuery := `
	SELECT is_done
	FROM public.tasks
	WHERE id = $1
	`

	row := repo.DB.Conn.QueryRow(ctx, sqlQuery, id)
	var isDone bool
	err := row.Scan(&isDone)
	if err != nil {
		err = fmt.Errorf("repo func TaskIsDone: %w", err)
		return false, err
	}

	return isDone, nil
}

func (repo *taskRepo) CompleteTask(ctx context.Context, taskId int64) (*domain.Task, error) {
	sqlQuery := `
	UPDATE public.tasks
	SET is_done = TRUE, finished_time = NOW()
	WHERE id = $1
	RETURNING *
	`

	row := repo.DB.Conn.QueryRow(ctx, sqlQuery, taskId)
	var (
		id           int64
		name         string
		description  string
		createdTime  time.Time
		isDone       bool
		finishedTime *time.Time
	)
	err := row.Scan(&id, &name, &description, &createdTime, &isDone, &finishedTime)

	if err != nil {
		err = fmt.Errorf("repo func CompleteTask: %w", err)
		return nil, err
	}

	task := domain.NewTask(
		id,
		name,
		description,
		createdTime,
		isDone,
		finishedTime,
	)
	return task, nil
}

func (repo *taskRepo) UncompleteTask(ctx context.Context, taskId int64) (*domain.Task, error) {
	sqlQuery := `
	UPDATE public.tasks
	SET is_done = FALSE, finished_time = NULL
	WHERE id = $1
	RETURNING *
	`

	row := repo.DB.Conn.QueryRow(ctx, sqlQuery, taskId)
	var (
		id           int64
		name         string
		description  string
		createdTime  time.Time
		isDone       bool
		finishedTime *time.Time
	)
	err := row.Scan(&id, &name, &description, &createdTime, &isDone, &finishedTime)

	if err != nil {
		err = fmt.Errorf("repo func UncompleteTask: %w", err)
		return nil, err
	}

	task := domain.NewTask(
		id,
		name,
		description,
		createdTime,
		isDone,
		finishedTime,
	)
	return task, nil
}
