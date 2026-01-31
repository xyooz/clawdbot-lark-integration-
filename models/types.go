package models

// Message represents the basic structure of a message from Lark
type Message struct {
    MsgID       string                 `json:"msg_id"`
    MessageType string                 `json:"msg_type"`
    ChatID      string                 `json:"chat_id"`
    ChatType    string                 `json:"chat_type"`
    Content     map[string]interface{} `json:"content"`
    Sender      Sender                 `json:"sender"`
    CreatedTime string                 `json:"create_time"`
}

// Sender represents the sender information
type Sender struct {
    ID       string `json:"sender_id"`
    Type     string `json:"sender_type"`
    TenantKey string `json:"tenant_key"`
}

// File represents file information
type File struct {
    FileKey     string `json:"file_key"`
    FileName    string `json:"file_name"`
    FileType    string `json:"file_type"`
    FileSize    int64  `json:"file_size"`
    DownloadURL string `json:"download_url"`
}

// Response represents the response structure
type Response struct {
    StatusCode int                    `json:"status_code"`
    Data       map[string]interface{} `json:"data"`
}

// LarkWebhookPayload represents the webhook payload
type LarkWebhookPayload struct {
    Schema string `json:"schema"`
    Header struct {
        EventID    string `json:"event_id"`
        TokenType  string `json:"token_type"`
        CreateTime string `json:"create_time"`
        EventType  string `json:"event_type"`
        TenantKey  string `json:"tenant_key"`
        AppID      string `json:"app_id"`
    } `json:"header"`
    Event interface{} `json:"event"`
}