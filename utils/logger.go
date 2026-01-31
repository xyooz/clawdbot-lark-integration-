package utils

import (
    "crypto/hmac"
    "crypto/sha256"
    "encoding/hex"
    "fmt"
    "log"
    "os"
    
    "github.com/sirupsen/logrus"
)

var Logger *logrus.Logger

func init() {
    Logger = logrus.New()
    Logger.SetFormatter(&logrus.TextFormatter{
        FullTimestamp: true,
        TimestampFormat: "2006-01-02 15:04:05",
    })
    
    // Set output to both stdout and a log file
    file, err := os.OpenFile("app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
    if err == nil {
        Logger.SetOutput(file)
    } else {
        Logger.Info("Failed to log to file, using default stderr")
    }
}

// ValidateSignature validates the signature of the incoming request
func ValidateSignature(signature, timestamp, nonce, secret string) bool {
    h := hmac.New(sha256.New, []byte(secret))
    h.Write([]byte(timestamp + nonce + signature))
    expectedSignature := hex.EncodeToString(h.Sum(nil))
    
    return hmac.Equal([]byte(signature), []byte(expectedSignature))
}

// LogInfo logs informational messages
func LogInfo(message string, fields map[string]interface{}) {
    entry := Logger.WithFields(logrus.Fields(fields))
    entry.Info(message)
}

// LogError logs error messages
func LogError(message string, fields map[string]interface{}) {
    entry := Logger.WithFields(logrus.Fields(fields))
    entry.Error(message)
}

// LogWarn logs warning messages
func LogWarn(message string, fields map[string]interface{}) {
    entry := Logger.WithFields(logrus.Fields(fields))
    entry.Warn(message)
}