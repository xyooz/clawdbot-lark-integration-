package services

import (
    "bytes"
    "encoding/json"
    "fmt"
    "io"
    "mime/multipart"
    "net/http"
    "os/exec"
    "path/filepath"
    "strings"
    "time"
    
    "clawdbot-lark-integration/config"
    "clawdbot-lark-integration/models"
    "clawdbot-lark-integration/utils"
)

// LarkService handles communication with Lark
type LarkService struct {
    client *http.Client
    config *config.Config
}

func NewLarkService(conf *config.Config) *LarkService {
    return &LarkService{
        client: &http.Client{Timeout: 30 * time.Second},
        config: conf,
    }
}

// SendMessage sends a message to a Lark chat
func (ls *LarkService) SendMessage(chatID string, content string) error {
    // Get access token first
    accessToken, err := ls.getAccessToken()
    if err != nil {
        utils.LogError("Failed to get access token", map[string]interface{}{
            "error": err.Error(),
        })
        return err
    }

    // Prepare message payload
    payload := map[string]interface{}{
        "chat_id": chatID,
        "msg_type": "text",
        "content": map[string]string{
            "text": content,
        },
    }

    payloadBytes, err := json.Marshal(payload)
    if err != nil {
        return err
    }

    // Send message
    req, err := http.NewRequest("POST", "https://open.feishu.cn/open-apis/im/v1/messages?receive_id_type=chat_id", bytes.NewBuffer(payloadBytes))
    if err != nil {
        return err
    }

    req.Header.Set("Authorization", "Bearer "+accessToken)
    req.Header.Set("Content-Type", "application/json; charset=utf-8")

    resp, err := ls.client.Do(req)
    if err != nil {
        return err
    }
    defer resp.Body.Close()

    if resp.StatusCode != 200 {
        body, _ := io.ReadAll(resp.Body)
        return fmt.Errorf("failed to send message: %d, body: %s", resp.StatusCode, string(body))
    }

    return nil
}

// getAccessToken gets the access token from Lark API
func (ls *LarkService) getAccessToken() (string, error) {
    payload := map[string]string{
        "app_id": ls.config.AppID,
        "app_secret": ls.config.AppSecret,
    }

    payloadBytes, err := json.Marshal(payload)
    if err != nil {
        return "", err
    }

    req, err := http.NewRequest("POST", "https://open.feishu.cn/open-apis/auth/v3/tenant_access_token/internal", bytes.NewBuffer(payloadBytes))
    if err != nil {
        return "", err
    }

    req.Header.Set("Content-Type", "application/json; charset=utf-8")

    resp, err := ls.client.Do(req)
    if err != nil {
        return "", err
    }
    defer resp.Body.Close()

    var result map[string]interface{}
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return "", err
    }

    if code, ok := result["code"].(float64); ok && code != 0 {
        return "", fmt.Errorf("get access token failed: %v", result["msg"])
    }

    if token, ok := result["tenant_access_token"].(string); ok {
        return token, nil
    }

    return "", fmt.Errorf("access token not found in response")
}

// DownloadFile downloads a file from Lark
func (ls *LarkService) DownloadFile(fileKey string) ([]byte, string, error) {
    accessToken, err := ls.getAccessToken()
    if err != nil {
        return nil, "", err
    }

    req, err := http.NewRequest("GET", fmt.Sprintf("https://open.feishu.cn/open-apis/im/v1/files/%s", fileKey), nil)
    if err != nil {
        return nil, "", err
    }

    req.Header.Set("Authorization", "Bearer "+accessToken)

    resp, err := ls.client.Do(req)
    if err != nil {
        return nil, "", err
    }
    defer resp.Body.Close()

    if resp.StatusCode != 200 {
        body, _ := io.ReadAll(resp.Body)
        return nil, "", fmt.Errorf("failed to download file: %d, body: %s", resp.StatusCode, string(body))
    }

    data, err := io.ReadAll(resp.Body)
    if err != nil {
        return nil, "", err
    }

    // Get filename from response headers
    disposition := resp.Header.Get("Content-Disposition")
    var filename string
    if strings.Contains(disposition, "filename=") {
        parts := strings.Split(disposition, "filename=")
        if len(parts) > 1 {
            filename = strings.Trim(parts[1], `"`)
        }
    }

    return data, filename, nil
}

// UploadFile uploads a file to Lark
func (ls *LarkService) UploadFile(filename string, data []byte) (string, error) {
    accessToken, err := ls.getAccessToken()
    if err != nil {
        return "", err
    }

    var buf bytes.Buffer
    writer := multipart.NewWriter(&buf)

    // Add file field
    fileWriter, err := writer.CreateFormFile("file", filename)
    if err != nil {
        return "", err
    }

    _, err = fileWriter.Write(data)
    if err != nil {
        return "", err
    }

    // Add other required fields
    writer.WriteField("file_type", getFileType(filepath.Ext(filename)))
    writer.WriteField("file_name", filename)

    writer.Close()

    req, err := http.NewRequest("POST", "https://open.feishu.cn/open-apis/im/v1/files", &buf)
    if err != nil {
        return "", err
    }

    req.Header.Set("Authorization", "Bearer "+accessToken)
    req.Header.Set("Content-Type", writer.FormDataContentType())

    resp, err := ls.client.Do(req)
    if err != nil {
        return "", err
    }
    defer resp.Body.Close()

    var result map[string]interface{}
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return "", err
    }

    if code, ok := result["code"].(float64); ok && code != 0 {
        return "", fmt.Errorf("upload file failed: %v", result["msg"])
    }

    if dataMap, ok := result["data"].(map[string]interface{}); ok {
        if fileKey, ok := dataMap["file_key"].(string); ok {
            return fileKey, nil
        }
    }

    return "", fmt.Errorf("file key not found in response")
}

// getFileType maps file extensions to Lark file types
func getFileType(ext string) string {
    ext = strings.ToLower(strings.TrimPrefix(ext, "."))
    switch ext {
    case "jpg", "jpeg", "png", "gif", "bmp":
        return "image"
    case "mp3", "wav", "m4a":
        return "audio"
    case "mp4", "mov", "avi":
        return "video"
    case "pdf":
        return "pdf"
    case "doc", "docx":
        return "document"
    case "xls", "xlsx":
        return "spreadsheet"
    case "ppt", "pptx":
        return "presentation"
    default:
        return "stream"
    }
}