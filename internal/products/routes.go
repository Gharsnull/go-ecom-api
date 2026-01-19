package products

import "github.com/go-chi/chi/v5"

type Deps struct {
	Repo Repository
}

func RegisterRoutes(r chi.Router, deps Deps) {
	service := NewService(deps.Repo)
	handler := NewHandler(service)

	r.Get("/products", handler.ListProducts)
	r.Get("/products/{id}", handler.FindProductByID)
}
