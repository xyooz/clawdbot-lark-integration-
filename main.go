package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"clawdbot-lark-integration/config"
	"clawdbot-lark-integration/handlers"
	"clawdbot-lark-integration/middleware"
	"clawdbot-lark-integration/services"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	conf := config.LoadConfig()

	// Initialize services
	larkService := services.NewLarkService(conf)
	aiService := services.NewAIService(conf)
	fileService := services.NewFileService()
	routeService := services.NewRouteService(aiService, fileService, larkService, conf)

	// Initialize handlers
	webhookHandler := handlers.NewWebhookHandler(routeService)
	fileHandler := handlers.NewFileHandler()
	healthHandler := handlers.NewHealthHandler()

	// Set Gin to release mode
	gin.SetMode(gin.ReleaseMode)

	// Create router
	router := gin.New()
	
	// Add recovery middleware
	router.Use(gin.Recovery())
	
	// Add custom logging middleware
	router.Use(func(c *gin.Context) {
		log.Printf("[%s] %s %s", time.Now().Format("2006-01-02 15:04:05"), c.Request.Method, c.Request.URL.Path)
		c.Next()
	})

	// Apply authentication middleware globally
	router.Use(middleware.AuthMiddleware(conf))

	// Define routes
	router.GET("/health", healthHandler.HealthCheck)
	router.POST("/webhook", webhookHandler.HandleWebhook)
	router.POST("/api/file/process", fileHandler.ProcessFile)

	// Create HTTP server
	srv := &http.Server{
		Addr:    ":" + conf.Port,
		Handler: router,
	}

	// Run server in a goroutine
	go func() {
		log.Printf("Starting server on port %s", conf.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	log.Println("Server initialized successfully")
	log.Printf("Listening on port %s", conf.Port)
	log.Println("Press Ctrl+C to stop the server")

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// Create a deadline for graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Attempt graceful shutdown
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}