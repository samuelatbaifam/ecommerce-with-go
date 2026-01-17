package server

import (
	"ecommerce/internal/products"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NewRouter() *chi.Mux {
	r := chi.NewRouter()

	r.Use(middleware.Logger)

	productsHandler := products.NewHandler()

	r.Get("/products", productsHandler.List)
	r.Post("/products", productsHandler.Create)
	r.Get("/products/{id}", productsHandler.Get)
	r.Patch("/products/{id}", productsHandler.Update)
	r.Delete("/products/{id}", productsHandler.Delete)

	return r
}
