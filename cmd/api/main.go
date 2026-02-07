package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/appdrop/mini-app-config-api/internal/db"
	"github.com/appdrop/mini-app-config-api/internal/handlers"
	"github.com/appdrop/mini-app-config-api/internal/middleware"
	"github.com/go-chi/chi/v5"
)

func main() {
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		connStr = "postgres://localhost:5432/miniapp?sslmode=disable"
	}
	ctx := context.Background()
	database, err := db.New(ctx, connStr)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer database.Close()

	pages := &handlers.PagesHandler{Store: database}
	widgets := &handlers.WidgetsHandler{Store: database}

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Route("/pages", func(r chi.Router) {
		r.Get("/", pages.List)
		r.Post("/", pages.Create)
		r.Get("/{id}", pages.GetByID)
		r.Put("/{id}", pages.Update)
		r.Delete("/{id}", pages.Delete)
		r.Post("/{id}/widgets", widgets.Create)
		r.Post("/{id}/widgets/reorder", widgets.Reorder)
	})
	r.Put("/widgets/{id}", widgets.Update)
	r.Delete("/widgets/{id}", widgets.Delete)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	srv := &http.Server{Addr: ":" + port, Handler: r}
	go func() {
		log.Printf("listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
