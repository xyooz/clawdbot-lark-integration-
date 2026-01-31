package middleware

import (
    "net/http"
    "clawdbot-lark-integration/config"
    "clawdbot-lark-integration/utils"
    
    "github.com/gin-gonic/gin"
)

// AuthMiddleware handles authentication for incoming requests
func AuthMiddleware(conf *config.Config) gin.HandlerFunc {
    return func(c *gin.Context) {
        // Check if IP is allowed
        if !utils.IsAllowedIP(c.Request, conf.AllowedIPs) {
            c.JSON(http.StatusForbidden, gin.H{
                "error": "IP not allowed",
            })
            c.Abort()
            return
        }

        // For webhook endpoints, validate verification token
        if c.Request.URL.Path == "/webhook" {
            // In Lark's case, we typically validate using verification token
            // that's sent in the request body or header
            // This is a simplified example
            token := c.GetHeader("X-Lark-Verification-Token") // Example header
            if token != "" && !utils.ValidateVerificationToken(token, conf.VerificationToken) {
                c.JSON(http.StatusUnauthorized, gin.H{
                    "error": "Invalid verification token",
                })
                c.Abort()
                return
            }
        }

        // Continue with the request
        c.Next()
    }
}

// RateLimitMiddleware handles rate limiting
func RateLimitMiddleware(limit int) gin.HandlerFunc {
    // Simple in-memory counter (for production, consider Redis or other solutions)
    var requestCount int
    return func(c *gin.Context) {
        requestCount++
        if requestCount > limit {
            c.JSON(http.StatusTooManyRequests, gin.H{
                "error": "Rate limit exceeded",
            })
            c.Abort()
            return
        }
        
        c.Next()
    }
}