package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/rbx0o/go-todo-api/internal/core/apperr"
	"github.com/rbx0o/go-todo-api/internal/tasks/transport/dto"
)

func (h *handler) DeleteTask(response http.ResponseWriter, request *http.Request) {
	h.logger.Info("DELETE /tasks started")
	defer h.logger.Info("DELETE /tasks finished")

	id, err := strconv.ParseInt(request.PathValue("id"), 10, 64)
	if err != nil {
		err = fmt.Errorf("DELETE /tasks failed to fetch id: %w", err)
		h.logger.Error(err.Error())
		http.Error(response, err.Error(), http.StatusBadRequest)
		return
	}

	task, err := h.service.DeleteTask(request.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, apperr.TaskNotFound):
			err = fmt.Errorf("DELETE /tasks failed to find task: %w", err)
			h.logger.Error(err.Error())
			http.Error(response, err.Error(), http.StatusNotFound)
			return
		default:
			err = fmt.Errorf("DELETE /tasks failed: %w", err)
			h.logger.Error(err.Error())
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
		err = fmt.Errorf("DELETE /tasks encode JSON failed: %w", err)
		h.logger.Error(err.Error())
		http.Error(response, err.Error(), http.StatusInternalServerError)
		return
	}

	response.WriteHeader(http.StatusOK)
	_, err = response.Write(b)
	if err != nil {
		err = fmt.Errorf("DELETE /tasks write response failed")
		h.logger.Error(err.Error())
		return
	}
}
