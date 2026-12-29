package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"blogapp/backend/config"
	"blogapp/backend/db"
	"blogapp/backend/handlers"
	"blogapp/backend/middleware"
)

func main() {
	cfg := config.Load()

	database, err := db.Connect(cfg.MongoURI, cfg.MongoDB)
	if err != nil {
		log.Fatalf("database init failed: %v", err)
	}

	authHandler := handlers.NewAuthHandler(database, cfg.JWTSecret)
	blogHandler := handlers.NewBlogHandler(database)

	mux := http.NewServeMux()

	// Health route
	mux.HandleFunc("GET /api/{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("API is working"))
	})
	mux.HandleFunc("GET /api", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("API is working"))
	})

	// Auth routes
	mux.HandleFunc("POST /api/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/auth/login", authHandler.Login)

	// Protected blog routes
	mux.HandleFunc("GET /api/blogs/getBlogs", middleware.RequireAuth(cfg.JWTSecret, blogHandler.GetBlogs))
	mux.HandleFunc("POST /api/blogs/add", middleware.RequireAuth(cfg.JWTSecret, blogHandler.AddBlog))
	mux.HandleFunc("DELETE /api/blogs/delete/{id}", middleware.RequireAuth(cfg.JWTSecret, blogHandler.DeleteBlog))
	mux.HandleFunc("PUT /api/blogs/update/{id}", middleware.RequireAuth(cfg.JWTSecret, blogHandler.UpdateBlog))

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           middleware.CORS(mux),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		log.Printf("server is running on port %s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server failed: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Println("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("server shutdown error: %v", err)
	}
	if err := database.Disconnect(ctx); err != nil {
		log.Printf("mongo disconnect error: %v", err)
	}
}
