package handlers

import (
    "encoding/json"
    "fmt"
    "net/http"
    "path/filepath"
    "time"
    
    "clawdbot-lark-integration/models"
    "clawdbot-lark-integration/services"
    "clawdbot-lark-integration/utils"
    
    "github.com/gin-gonic/gin"
)

// WebhookHandler handles incoming webhook requests from Lark
type WebhookHandler struct {
    routeService *services.RouteService
}

func NewWebhookHandler(routeSvc *services.RouteService) *WebhookHandler {
    return &WebhookHandler{
        routeService: routeSvc,
    }
}

// HandleWebhook processes incoming webhook requests
func (wh *WebhookHandler) HandleWebhook(c *gin.Context) {
    var payload models.LarkWebhookPayload
    
    // Parse the incoming JSON payload
    if err := c.ShouldBindJSON(&payload); err != nil {
        utils.LogError("Failed to parse webhook payload", map[string]interface{}{
            "error": err.Error(),
            "client_ip": c.ClientIP(),
        })
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
        return
    }
    
    // Log the received event
    utils.LogInfo("Received webhook event", map[string]interface{}{
        "event_type": payload.Header.EventType,
        "event_id": payload.Header.EventID,
        "app_id": payload.Header.AppID,
    })
    
    // Handle different event types
    switch payload.Header.EventType {
    case "im.message.receive_v1":
        wh.handleMessageReceive(c, payload)
    case "im.message.message_read_v1":
        // Message read events - no response needed
        c.JSON(http.StatusOK, gin.H{"msg": "Message read event received"})
        return
    default:
        utils.LogInfo("Unhandled event type", map[string]interface{}{
            "event_type": payload.Header.EventType,
        })
        c.JSON(http.StatusOK, gin.H{"msg": "Event type not handled"})
        return
    }
}

// handleMessageReceive handles incoming messages
func (wh *WebhookHandler) handleMessageReceive(c *gin.Context, payload models.LarkWebhookPayload) {
    // Extract message from payload
    messageData, ok := payload.Event.(map[string]interface{})
    if !ok {
        utils.LogError("Invalid message data format", nil)
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid message format"})
        return
    }
    
    // Convert to our Message struct
    msg := models.Message{
        MsgID:       getStringValue(messageData, "message_id"),
        MessageType: getStringValue(messageData, "msg_type"),
        ChatID:      getStringValue(messageData, "chat_id"),
        ChatType:    getStringValue(messageData, "chat_type"),
    }
    
    // Parse content
    if contentData, ok := messageData["content"].(string); ok {
        // Content is a JSON string, need to unmarshal it
        var contentMap map[string]interface{}
        if err := json.Unmarshal([]byte(contentData), &contentMap); err == nil {
            msg.Content = contentMap
        } else {
            // If parsing fails, store as text
            msg.Content = map[string]interface{}{"text": contentData}
        }
    }
    
    // Parse sender
    if senderData, ok := messageData["sender"].(map[string]interface{}); ok {
        msg.Sender.ID = getStringValue(senderData, "sender_id")
        msg.Sender.Type = getStringValue(senderData, "sender_type")
        if tenantKey, ok := senderData["tenant_key"].(string); ok {
            msg.Sender.TenantKey = tenantKey
        }
    }
    
    // Log message receipt
    utils.LogInfo("Received message", map[string]interface{}{
        "msg_id": msg.MsgID,
        "chat_id": msg.ChatID,
        "msg_type": msg.MessageType,
        "sender_id": msg.Sender.ID,
    })
    
    // Process the message based on type
    var responseText string
    var err error
    
    switch msg.MessageType {
    case "text":
        responseText, err = wh.routeService.ProcessMessage(&msg)
        if err != nil {
            utils.LogError("Failed to process text message", map[string]interface{}{
                "msg_id": msg.MsgID,
                "error": err.Error(),
            })
            responseText = "Sorry, I encountered an error processing your message."
        }
        
    case "image", "file", "audio", "media":
        responseText, err = wh.routeService.ProcessFileMessage(&msg)
        if err != nil {
            utils.LogError("Failed to process file message", map[string]interface{}{
                "msg_id": msg.MsgID,
                "error": err.Error(),
            })
            responseText = "Sorry, I encountered an error processing your file."
        }
        
    default:
        responseText = fmt.Sprintf("I received a %s message but I'm not sure how to handle it yet. I can help with text messages and files!", msg.MessageType)
    }
    
    // Send response back to the user
    if responseText != "" {
        // For now, we'll just log the response - in a real implementation
        // we would send this back to the Lark chat
        utils.LogInfo("Generated response", map[string]interface{}{
            "msg_id": msg.MsgID,
            "response_length": len(responseText),
        })
        
        // Optionally, send the response back to Lark
        // err = wh.larkService.SendMessage(msg.ChatID, responseText)
        // if err != nil {
        //     utils.LogError("Failed to send response to Lark", map[string]interface{}{
        //         "msg_id": msg.MsgID,
        //         "error": err.Error(),
        //     })
        // }
    }
    
    // Respond to webhook acknowledging receipt
    c.JSON(http.StatusOK, gin.H{
        "msg": "Message processed successfully",
        "processed_msg_id": msg.MsgID,
    })
}

// getStringValue safely extracts a string value from a map
func getStringValue(data map[string]interface{}, key string) string {
    if val, ok := data[key]; ok {
        if str, ok := val.(string); ok {
            return str
        }
    }
    return ""
}

// HealthCheck provides a health check endpoint
func (wh *WebhookHandler) HealthCheck(c *gin.Context) {
    c.JSON(http.StatusOK, gin.H{
        "status": "healthy",
        "service": "lark-webhook-handler",
        "timestamp": time.Now().Unix(),
    })
}