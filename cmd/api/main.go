// @title Beauty Store API
// @version 1.0
// @description API documentation for Beauty Store
// @host localhost:8080
// @BasePath /api/v1
// @schemes http
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/michaelutoh/beauty-store-api/internal/config"
	"github.com/michaelutoh/beauty-store-api/internal/database"
	"github.com/michaelutoh/beauty-store-api/internal/routes"

	_ "github.com/michaelutoh/beauty-store-api/docs"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Connect to MongoDB
	db := database.ConnectMongoDB(cfg)
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := db.Disconnect(ctx); err != nil {
			log.Fatal(err)
		}
	}()

	mongoDatabase := db.Database(cfg.MongoDatabase)
	if err := database.CreateIndexes(mongoDatabase); err != nil {
		log.Printf("Warning: Failed to create indexes: %v", err)
	}

	// Setup routes
	router := routes.SetupRoutes(db, cfg)

	// Create server
	srv := &http.Server{
		Addr:           ":" + cfg.Port,
		Handler:        router,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("🚀 Server starting on port %s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("🛑 Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("✅ Server exited gracefully")
}
