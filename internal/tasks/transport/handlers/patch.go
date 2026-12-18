package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/rbx0o/go-todo-api/internal/core/apperr"
	"github.com/rbx0o/go-todo-api/internal/core/domain"
	"github.com/rbx0o/go-todo-api/internal/tasks/transport/dto"
)

func (h *handler) PatchDoneTask(response http.ResponseWriter, request *http.Request) {
	h.logger.Info("PATCH /tasks started")
	defer h.logger.Info("PATCH /tasks finished")

	id, err := strconv.ParseInt(request.PathValue("id"), 10, 64)
	if err != nil {
		err = fmt.Errorf("PATCH /tasks failed to fetch id: %w", err)
		h.logger.Error(err.Error())
		http.Error(response, err.Error(), http.StatusBadRequest)
		return
	}

	var dtoTaskIsDone dto.TaskIsDone
	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&dtoTaskIsDone)
	if err != nil {
		err = fmt.Errorf("PATCH /tasks decode JSON body failed: %w", err)
		h.logger.Error(err.Error())
		http.Error(response, err.Error(), http.StatusBadRequest)
		return
	}

	var task *domain.Task
	task, err = h.service.UpdateDoneTask(request.Context(), id, dtoTaskIsDone.IsDone)
	if err != nil {
		switch {
		case errors.Is(err, apperr.TaskAlreadyIsDone):
			err = fmt.Errorf("PATCH /tasks failed to complete task: %w", err)
			h.logger.Warn(err.Error())
			http.Error(response, err.Error(), http.StatusBadRequest)
			return
		case errors.Is(err, apperr.TaskIsNotDoneYet):
			err = fmt.Errorf("PATCH /tasks failed to reopen task: %w", err)
			h.logger.Warn(err.Error())
			http.Error(response, err.Error(), http.StatusBadRequest)
			return
		case errors.Is(err, apperr.UnexpectedError):
			err = fmt.Errorf("PATCH /tasks failed: %w", err)
			h.logger.Warn(err.Error())
			http.Error(response, err.Error(), http.StatusInternalServerError)
			return
		case errors.Is(err, apperr.TaskNotFound):
			err = fmt.Errorf("PATCH /tasks failed to find task: %w", err)
			h.logger.Warn(err.Error())
			http.Error(response, err.Error(), http.StatusNotFound)
			return
		default:
			err = fmt.Errorf("PATCH /tasks failed: %w", err)
			h.logger.Warn(err.Error())
			http.Error(response, err.Error(), http.StatusInternalServerError)
			return
		}
	}

	taskCopy := task.Get()
	dtoTask := dto.Task{
		ID:           taskCopy.ID,
		Name:         taskCopy.Name,
		Description:  taskCopy.Description,
		CreatedTime:  taskCopy.CreatedTime,
		IsDone:       taskCopy.IsDone,
		FinishedTime: taskCopy.FinishedTime,
	}

	b, err := json.MarshalIndent(dtoTask, "", "	")
	if err != nil {
		err = fmt.Errorf("PATCH /tasks encode JSON failed: %w", err)
		h.logger.Error(err.Error())
		http.Error(response, err.Error(), http.StatusInternalServerError)
		return
	}

	response.WriteHeader(http.StatusOK)
	_, err = response.Write(b)
	if err != nil {
		err = fmt.Errorf("PATCH /tasks write response failed: %w", err)
		h.logger.Error(err.Error())
		return
	}
}
