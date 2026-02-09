package main

import (
	"log"
	"net/http"

	"github.com/alihassan/go-auth-service/internal/config"
	"github.com/alihassan/go-auth-service/internal/db"
	"github.com/alihassan/go-auth-service/internal/handlers"
	"github.com/alihassan/go-auth-service/internal/middleware"
	"github.com/go-chi/chi/v5"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("failed to load config:", err)
	}

	database, err := db.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("failed to connect to database:", err)
	}
	defer database.Close()

	authHandler := &handlers.AuthHandler{
		DB:        database,
		JWTSecret: cfg.JWTSecret,
	}
	protectedHandler := &handlers.ProtectedHandler{
		DB: database,
	}

	r := chi.NewRouter()

	r.Post("/register", authHandler.Register)
	r.Post("/login", authHandler.Login)

	r.Group(func(r chi.Router) {
		r.Use(middleware.JWTAuth(cfg.JWTSecret))
		r.Get("/me", protectedHandler.Me)
	})

	log.Printf("server starting on :%s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, r); err != nil {
		log.Fatal("server failed:", err)
	}
}
