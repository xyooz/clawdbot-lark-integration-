package main

import (
	"context"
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
	routeService := services.NewRouteService(aiService, fileService, larkService)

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

	// Define routes - only include webhook if using webhook mode
	if !conf.EnableLongConnection {
		router.POST("/webhook", webhookHandler.HandleWebhook)
	}
	
	// Always include health and file processing endpoints
	router.GET("/health", healthHandler.HealthCheck)
	router.POST("/api/file/process", fileHandler.ProcessFile)

	// Create HTTP server
	srv := &http.Server{
		Addr:    ":" + conf.Port,
		Handler: router,
	}

	// Context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start the appropriate mode based on configuration
	if conf.EnableLongConnection {
		// Start long connection service
		longConnService := services.NewLongConnectionService(conf, routeService)
		
		// Run HTTP server in a goroutine for health checks and file processing
		go func() {
			log.Printf("Starting HTTP server on port %s for health checks and file processing", conf.Port)
			if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Printf("HTTP server error: %v", err)
			}
		}()
		
		// Start long connection in main goroutine
		log.Println("Starting long connection to Lark...")
		go func() {
			if err := longConnService.StartLongConnection(ctx); err != nil {
				log.Printf("Long connection error: %v", err)
			}
		}()
	} else {
		// Run in webhook mode (traditional HTTP server)
		go func() {
			log.Printf("Starting webhook server on port %s", conf.Port)
			if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatalf("Failed to start server: %v", err)
			}
		}()
	}

	log.Println("Server initialized successfully")
	if conf.EnableLongConnection {
		log.Println("Running in long connection mode")
	} else {
		log.Println("Running in webhook mode")
	}
	log.Printf("Listening on port %s", conf.Port)
	log.Println("Press Ctrl+C to stop the server")

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// Create a deadline for graceful shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	// Attempt graceful shutdown of HTTP server
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP server shutdown error: %v", err)
	}

	cancel() // Cancel the long connection context

	log.Println("Server exited")
}