package example

import "net/http"

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) HandleExample(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello from example!"))
}
