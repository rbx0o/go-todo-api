package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/rbx0o/go-todo-api/internal/tasks/transport/dto"
)

func (h *handler) DeleteTask(response http.ResponseWriter, request *http.Request) {
	h.logger.Info("start DELETE /tasks endpoint")
	defer h.logger.Info("end DELETE /tasks endpoint")

	id, err := strconv.ParseInt(request.PathValue("id"), 10, 64)
	if err != nil {
		err = fmt.Errorf("handler DeleteTask convert id to int64 error: %w", err)
		h.logger.Error(err.Error())

		http.Error(response, err.Error(), http.StatusInternalServerError)
		return
	}

	ctx := request.Context()

	task, err := h.service.DeleteTask(ctx, id)
	if err != nil {
		err = fmt.Errorf("handler DeleteTask complete task: %w", err)
		h.logger.Error(err.Error())

		http.Error(response, err.Error(), http.StatusInternalServerError)
		return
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
		err = fmt.Errorf("handler DeleteTask json convert: %w", err)
		h.logger.Error(err.Error())

		http.Error(response, err.Error(), http.StatusInternalServerError)
		return
	}
	response.WriteHeader(http.StatusOK)
	response.Write(b)
}
