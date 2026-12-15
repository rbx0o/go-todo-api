package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/rbx0o/go-todo-api/internal/tasks/transport/dto"
)

func (h *handler) GetAll(response http.ResponseWriter, request *http.Request) {
	h.logger.Info("start GET /tasks endpoint")
	defer h.logger.Info("end GET /tasks endpoint")
	ctx := request.Context()

	tmpTasks, err := h.service.GetAll(ctx)
	if err != nil {
		err = fmt.Errorf("GET /tasks handler error from service.GetAll: %w", err) // FIXME: Изменить ошибку
		h.logger.Error(err.Error())
		http.Error(response, err.Error(), http.StatusInternalServerError)
		return
	}

	tasks := make(map[int64]dto.Task, len(tmpTasks))
	for key, value := range tmpTasks {
		tmpTaskCopy := value.Get()
		tmpDtoTask := dto.Task{
			ID:           tmpTaskCopy.ID,
			Name:         tmpTaskCopy.Name,
			Description:  tmpTaskCopy.Description,
			CreatedTime:  tmpTaskCopy.CreatedTime,
			IsDone:       tmpTaskCopy.IsDone,
			FinishedTime: tmpTaskCopy.FinishedTime,
		}
		tasks[key] = tmpDtoTask
	}

	b, err := json.MarshalIndent(tasks, "", "	")
	if err != nil {
		err = fmt.Errorf("GET /tasks handler error from service.GetAll: %w", err) // FIXME: Изменить ошибку
		h.logger.Error(err.Error())
		http.Error(response, err.Error(), http.StatusInternalServerError)
		return
	}

	response.WriteHeader(http.StatusOK)
	_, err = response.Write(b)
	if err != nil {
		err = fmt.Errorf("GET /tasks handler error from service.GetAll: %w", err) // FIXME: Изменить ошибку
		h.logger.Error(err.Error())
	}
}
