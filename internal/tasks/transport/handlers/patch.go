package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/rbx0o/go-todo-api/internal/core/domain"
	"github.com/rbx0o/go-todo-api/internal/tasks/transport/dto"
)

func (h *handler) PatchDoneTask(response http.ResponseWriter, request *http.Request) {
	h.logger.Info("start PATCH /tasks/ endpoint")
	defer h.logger.Info("end PATCH /tasks/ endpoint")

	id, err := strconv.ParseInt(request.PathValue("id"), 10, 64)
	if err != nil {
		err = fmt.Errorf("handler PatchDoneTask convert id to int64 error: %w", err)
		h.logger.Error(err.Error())

		http.Error(response, err.Error(), http.StatusInternalServerError)
		return
	}

	var dtoTaskIsDone dto.TaskIsDone
	err = json.NewDecoder(request.Body).Decode(&dtoTaskIsDone)
	if err != nil {
		err = fmt.Errorf("handler PatchDoneTask parse from body: %w", err)
		h.logger.Error(err.Error())

		http.Error(response, err.Error(), http.StatusInternalServerError)
		return
	}

	var task *domain.Task
	if dtoTaskIsDone.IsDone {
		task, err = h.service.CompleteTask(request.Context(), id)
		if err != nil {
			// TODO: Обрабатывать ещё одну ошибку отдельно
			err = fmt.Errorf("handler PatchDoneTask complete task: %w", err)
			h.logger.Error(err.Error())

			http.Error(response, err.Error(), http.StatusInternalServerError)
			return
		}
	} else {
		task, err = h.service.ReopenTask(request.Context(), id)
		if err != nil {
			// TODO: Обрабатывать ещё одну ошибку отдельно
			err = fmt.Errorf("handler PatchDoneTask complete task: %w", err)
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
		err = fmt.Errorf("handler PatchDoneTask json convert: %w", err)
		h.logger.Error(err.Error())

		http.Error(response, err.Error(), http.StatusInternalServerError)
		return
	}
	response.WriteHeader(http.StatusOK)
	response.Write(b)
}
