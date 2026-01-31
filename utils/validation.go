package utils

import (
    "net/http"
    "strings"
)

// IsAllowedIP checks if the request comes from an allowed IP
func IsAllowedIP(r *http.Request, allowedIPs []string) bool {
    remoteAddr := r.RemoteAddr
    
    // Extract IP from address (format might be ip:port)
    if colonIndex := strings.LastIndex(remoteAddr, ":"); colonIndex != -1 {
        remoteAddr = remoteAddr[:colonIndex]
    }
    
    for _, allowedIP := range allowedIPs {
        if remoteAddr == allowedIP || strings.HasPrefix(remoteAddr, allowedIP) {
            return true
        }
    }
    
    return false
}

// ValidateVerificationToken checks if the verification token is valid
func ValidateVerificationToken(receivedToken, expectedToken string) bool {
    return receivedToken == expectedToken
}