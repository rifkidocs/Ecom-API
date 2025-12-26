package products

import "net/http"

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{service: service}
}

func (h *handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	// 1. Call The Services -> List Product
	// 2. Return JSON in HTTP Response
}
