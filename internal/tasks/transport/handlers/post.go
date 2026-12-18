package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/rbx0o/go-todo-api/internal/tasks/transport/dto"
)

func (h *handler) AddTask(response http.ResponseWriter, request *http.Request) {
	h.logger.Info("POST /tasks started")
	defer h.logger.Info("POST /tasks finished")

	var dtoTaskToAdd dto.TaskToAdd
	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()
	err := decoder.Decode(&dtoTaskToAdd)
	if err != nil {
		err = fmt.Errorf("POST /tasks decode JSON body failed: %w", err)
		h.logger.Error(err.Error())
		http.Error(response, err.Error(), http.StatusBadRequest)
		return
	}

	task, err := h.service.AddTask(request.Context(), dtoTaskToAdd.Name, dtoTaskToAdd.Description, dtoTaskToAdd.CreatedTime)
	if err != nil {
		err = fmt.Errorf("POST /tasks failed: %w", err)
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
		err = fmt.Errorf("POST /tasks encode JSON failed: %w", err)
		h.logger.Error(err.Error())
		http.Error(response, err.Error(), http.StatusInternalServerError)
		return
	}

	response.WriteHeader(http.StatusOK)
	_, err = response.Write(b)
	if err != nil {
		err = fmt.Errorf("POST /tasks write response failed: %w", err)
		h.logger.Error(err.Error())
		return
	}
}
