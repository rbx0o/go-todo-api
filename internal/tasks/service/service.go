package service

import (
	"context"
	"time"

	"github.com/rbx0o/go-todo-api/internal/core/apperr"
	"github.com/rbx0o/go-todo-api/internal/core/domain"
	"github.com/rbx0o/go-todo-api/internal/tasks/repository"
	"go.uber.org/zap"
)

type TaskServiceInterface interface {
	GetAll(context.Context) (map[int64]domain.Task, error)
	UpdateDoneTask(ctx context.Context, id int64, isDoneOut bool) (*domain.Task, error)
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

func (service *taskService) UpdateDoneTask(ctx context.Context, id int64, isDoneOut bool) (*domain.Task, error) {
	ctxCheck, ctxCheckCancel := context.WithTimeout(ctx, 5*time.Second)
	ctxMain, ctxMainCancel := context.WithTimeout(ctx, 5*time.Second)

	defer func() {
		ctxCheckCancel()
		ctxMainCancel()
	}()

	isDone, err := service.repo.TaskIsDone(ctxCheck, id)
	if err != nil {
		return nil, err
	}

	switch isDoneOut {
	case true:
		if isDone == isDoneOut {
			return nil, apperr.TaskAlreadyIsDone
		}
		return service.repo.CompleteTask(ctxMain, id)
	case false:
		if isDone == isDoneOut {
			return nil, apperr.TaskIsNotDoneYet
		}
		return service.repo.ReopenTask(ctxMain, id)
	default:
		return nil, apperr.UnexpectedError
	}
}

func (service *taskService) AddTask(ctx context.Context, nameTask string, descriptionTask string, createdTimeTask time.Time) (*domain.Task, error) {
	return service.repo.AddTask(ctx, nameTask, descriptionTask, createdTimeTask)
}

func (service *taskService) DeleteTask(ctx context.Context, id int64) (*domain.Task, error) {
	return service.repo.DeleteTask(ctx, id)
}
