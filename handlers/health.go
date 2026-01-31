package handlers

import (
    "net/http"
    "time"
    
    "github.com/gin-gonic/gin"
)

// HealthHandler provides health check functionality
type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
    return &HealthHandler{}
}

// HealthCheck provides a health check endpoint
func (hh *HealthHandler) HealthCheck(c *gin.Context) {
    c.JSON(http.StatusOK, gin.H{
        "status": "healthy",
        "service": "lark-integration-service",
        "timestamp": time.Now().Unix(),
        "uptime": time.Since(startTime).Seconds(),
    })
}

// startTime records when the service started
var startTime = time.Now()