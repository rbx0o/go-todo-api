package handlers

import "net/http"

func (h *handler) CompleteTask(response http.ResponseWriter, request *http.Request) {
	h.logger.Info("start PATCH /tasks/complete endpoint")
	defer h.logger.Info("end PATCH /tasks/complete endpoint")

}

func (h *handler) UncompleteTask(response http.ResponseWriter, request *http.Request) {

}
