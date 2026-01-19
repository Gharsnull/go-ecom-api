package main

import (
	"log"
	"net/http"
	"time"

	repo "github.com/gharsnull/go-ecom/internal/adapters/postgresql/sqlc"
	"github.com/gharsnull/go-ecom/internal/app"
	"github.com/gharsnull/go-ecom/internal/orders"
	"github.com/gharsnull/go-ecom/internal/products"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"
)

func (app *application) mount(deps app.Deps) http.Handler {
	r := chi.NewRouter()

	// A good base middleware stack
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Set a timeout value on the request context (ctx), that will signal
	// through ctx.Done() that the request has timed out and further
	// processing should be stopped.
	r.Use(middleware.Timeout(60 * time.Second))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("all good"))
	})

	// productService := products.NewService(repo.New(app.db))
	// productHandler := products.NewHandler(productService)
	// r.Get("/products", productHandler.ListProducts)
	// r.Get("/products/{id}", productHandler.FindProductByID)
	products.RegisterRoutes(r, products.Deps{
		Repo: deps.Repos.Products,
	})

	orderService := orders.NewService(repo.New(app.db), app.db)
	ordersHandler := orders.NewHandler(orderService)
	r.Post("/orders", ordersHandler.PlaceOrder)

	// http.ListenAndServe(":3000", r)

	return r
}

func (app *application) run(h http.Handler) error {
	srv := &http.Server{
		Addr:         app.config.address,
		Handler:      h,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 10,
		IdleTimeout:  time.Minute,
	}

	log.Printf("Server has started at addr %s", app.config.address)

	return srv.ListenAndServe()
}

type application struct {
	config config
	db     *pgx.Conn
}

type config struct {
	address string
	db      dbConfig
}

type dbConfig struct {
	dsn string
}
