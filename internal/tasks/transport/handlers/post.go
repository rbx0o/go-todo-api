package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/rbx0o/go-todo-api/internal/tasks/transport/dto"
)

func (h *handler) AddTask(response http.ResponseWriter, request *http.Request) {
	h.logger.Info("start POST /tasks endpoint")
	defer h.logger.Info("end POST /tasks endpoint")

	var dtoTaskToAdd dto.TaskToAdd
	err := json.NewDecoder(request.Body).Decode(&dtoTaskToAdd)
	if err != nil {
		err = fmt.Errorf("handler AddTask parse from body: %w", err)
		h.logger.Error(err.Error())

		http.Error(response, err.Error(), http.StatusInternalServerError)
		return
	}

	ctx := request.Context()

	task, err := h.service.AddTask(ctx, dtoTaskToAdd.Name, dtoTaskToAdd.Description, dtoTaskToAdd.CreatedTime)
	if err != nil {
		err = fmt.Errorf("handler AddTask complete task: %w", err)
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
		err = fmt.Errorf("handler AddTask json convert: %w", err)
		h.logger.Error(err.Error())

		http.Error(response, err.Error(), http.StatusInternalServerError)
		return
	}
	response.WriteHeader(http.StatusOK)
	response.Write(b)
}
