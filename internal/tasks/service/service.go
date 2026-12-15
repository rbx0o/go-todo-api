package service

import (
	"context"
	"fmt"
	"time"

	"github.com/rbx0o/go-todo-api/internal/core/apperr"
	"github.com/rbx0o/go-todo-api/internal/core/domain"
	"github.com/rbx0o/go-todo-api/internal/tasks/repository"
	"go.uber.org/zap"
)

type TaskServiceInterface interface {
	GetAll(context.Context) (map[int64]domain.Task, error)
	CompleteTask(ctx context.Context, id int64) (*domain.Task, error)
	ReopenTask(ctx context.Context, id int64) (*domain.Task, error)
	AddTask(ctx context.Context, nameTask string, descriptionTask string, createdTimeTask time.Time) (*domain.Task, error)
	DeleteTask(ctx context.Context, id int64) (*domain.Task, error)
}

type taskService struct {
	repo   repository.TaskRepoInterface
	logger *zap.Logger
}

func NewTaskService(repo repository.TaskRepoInterface, logger *zap.Logger) *taskService {
	return &taskService{
		repo:   repo,
		logger: logger,
	}
}

func (service *taskService) GetAll(ctx context.Context) (map[int64]domain.Task, error) {
	return service.repo.GetAll(ctx)
}

func (service *taskService) CompleteTask(ctx context.Context, id int64) (*domain.Task, error) {
	ctx1, ctx1Cancel := context.WithTimeout(ctx, 5*time.Second)
	ctx2, ctx2Cancel := context.WithTimeout(ctx, 5*time.Second)

	defer func() {
		ctx1Cancel()
		ctx2Cancel()
	}()

	isDone, err := service.repo.TaskIsDone(ctx1, id)
	if err != nil {
		err = fmt.Errorf("service CompleteTask: %w", err)
		return nil, err
	}

	if isDone == true {
		return nil, apperr.TaskAlreadyIsDone
	}

	task, err := service.repo.CompleteTask(ctx2, id)
	if err != nil {
		err = fmt.Errorf("service CompleteTask: %w", err)
		return nil, err
	}

	return task, nil
}

func (service *taskService) ReopenTask(ctx context.Context, id int64) (*domain.Task, error) {
	ctx1, ctx1Cancel := context.WithTimeout(ctx, 5*time.Second)
	ctx2, ctx2Cancel := context.WithTimeout(ctx, 5*time.Second)

	defer func() {
		ctx1Cancel()
		ctx2Cancel()
	}()

	isDone, err := service.repo.TaskIsDone(ctx1, id)
	if err != nil {
		err = fmt.Errorf("service ReopenTask: %w", err)
		return nil, err
	}

	if isDone == false {
		return nil, apperr.TaskIsNotDoneYet
	}

	task, err := service.repo.ReopenTask(ctx2, id)
	if err != nil {
		err = fmt.Errorf("service ReopenTask: %w", err)
		return nil, err
	}

	return task, nil
}

func (service *taskService) AddTask(ctx context.Context, nameTask string, descriptionTask string, createdTimeTask time.Time) (*domain.Task, error) {
	return service.repo.AddTask(ctx, nameTask, descriptionTask, createdTimeTask)
}

func (service *taskService) DeleteTask(ctx context.Context, id int64) (*domain.Task, error) {
	return service.repo.DeleteTask(ctx, id)
}
