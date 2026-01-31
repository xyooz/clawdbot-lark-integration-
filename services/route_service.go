package services

import (
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
    "strings"
    
    "clawdbot-lark-integration/config"
    "clawdbot-lark-integration/models"
    "clawdbot-lark-integration/utils"
)

// RouteService handles intelligent routing of requests
type RouteService struct {
    aiService    *AIService
    fileService  *FileService
    larkService  *LarkService
    config       *config.Config
}

func NewRouteService(aiSvc *AIService, fileSvc *FileService, larkSvc *LarkService, conf *config.Config) *RouteService {
    return &RouteService{
        aiService:   aiSvc,
        fileService: fileSvc,
        larkService: larkSvc,
        config:      conf,
    }
}

// ProcessMessage intelligently routes text messages
func (rs *RouteService) ProcessMessage(message *models.Message) (string, error) {
    // Extract the actual text content from the message
    var textContent string
    if content, ok := message.Content["text"]; ok {
        if textStr, ok := content.(string); ok {
            textContent = textStr
        }
    }
    
    // Determine if this is a simple or complex request
    isComplex := rs.isComplexRequest(textContent)
    
    if isComplex {
        utils.LogInfo("Routing to AI service", map[string]interface{}{
            "message_id": message.MsgID,
            "request_type": "complex",
        })
        return rs.aiService.ProcessText(textContent)
    } else {
        utils.LogInfo("Handling with local logic", map[string]interface{}{
            "message_id": message.MsgID,
            "request_type": "simple",
        })
        // For simple requests, we can implement basic logic here
        return rs.handleSimpleRequest(textContent)
    }
}

// ProcessFileMessage handles file-related messages
func (rs *RouteService) ProcessFileMessage(message *models.Message) (string, error) {
    // Extract file information from the message
    var fileKey, fileName string
    
    // Look for file information in the message content
    if content, ok := message.Content["file_key"]; ok {
        if fileKeyStr, ok := content.(string); ok {
            fileKey = fileKeyStr
        }
    }
    
    if content, ok := message.Content["file_name"]; ok {
        if fileNameStr, ok := content.(string); ok {
            fileName = fileNameStr
        }
    }
    
    // If we don't have the file info directly in content, it might be in the event part
    // This would be handled in the webhook processing
    
    // For now, let's assume we have the file info and proceed
    if fileKey == "" {
        return "No file information found in message", nil
    }
    
    // Download the file temporarily
    fileData, downloadedFileName, err := rs.larkService.DownloadFile(fileKey)
    if err != nil {
        return "", fmt.Errorf("failed to download file: %v", err)
    }
    
    // Save the file temporarily
    tempDir := filepath.Join(os.TempDir(), "lark_file_processing")
    if err := os.MkdirAll(tempDir, 0755); err != nil {
        return "", fmt.Errorf("failed to create temp directory: %v", err)
    }
    
    if downloadedFileName == "" {
        downloadedFileName = fileKey
    }
    
    tempFilePath := filepath.Join(tempDir, downloadedFileName)
    if err := os.WriteFile(tempFilePath, fileData, 0644); err != nil {
        return "", fmt.Errorf("failed to save file locally: %v", err)
    }
    
    // Determine what operation the user wants based on the message
    var operation string
    if content, ok := message.Content["text"]; ok {
        if textStr, ok := content.(string); ok {
            operation = rs.determineOperationFromText(textStr)
        }
    } else {
        // Default operation
        operation = "analyze"
    }
    
    // Process the file using the appropriate service
    result, err := rs.aiService.ProcessFile(tempFilePath, operation)
    if err != nil {
        // If AI service fails, try with file service
        result, err = rs.fileService.ProcessFile(tempFilePath, operation)
        if err != nil {
            return "", fmt.Errorf("file processing failed: %v", err)
        }
    }
    
    // Clean up temporary file
    defer os.Remove(tempFilePath)
    
    return result, nil
}

// determineOperationFromText analyzes the text to determine what operation to perform
func (rs *RouteService) determineOperationFromText(text string) string {
    lowerText := strings.ToLower(text)
    
    // Determine operation based on keywords
    if strings.Contains(lowerText, "convert") || strings.Contains(lowerText, "转换") {
        return "convert"
    }
    if strings.Contains(lowerText, "summary") || strings.Contains(lowerText, "summarize") || 
       strings.Contains(lowerText, "摘要") || strings.Contains(lowerText, "总结") {
        return "summarize"
    }
    if strings.Contains(lowerText, "extract") || strings.Contains(lowerText, "提取") {
        return "extract"
    }
    if strings.Contains(lowerText, "compress") || strings.Contains(lowerText, "压缩") {
        return "compress"
    }
    if strings.Contains(lowerText, "ocr") || strings.Contains(lowerText, "识别文字") {
        return "ocr"
    }
    if strings.Contains(lowerText, "transcribe") || strings.Contains(lowerText, "转录") {
        return "transcribe"
    }
    if strings.Contains(lowerText, "analyze") || strings.Contains(lowerText, "分析") {
        return "analyze"
    }
    if strings.Contains(lowerText, "format") || strings.Contains(lowerText, "格式") {
        return "format"
    }
    
    // Default operation
    return "analyze"
}

// isComplexRequest determines if a request requires AI processing
func (rs *RouteService) isComplexRequest(text string) bool {
    // Define criteria for complex requests
    // Complex requests typically involve:
    // - Analysis, summarization, creation
    // - Questions requiring knowledge
    // - Requests for opinions or explanations
    // - Processing of complex content
    
    lowerText := strings.ToLower(text)
    
    // Keywords that suggest complex processing
    complexKeywords := []string{
        "analyze", "analysis", "summarize", "summary", "explain", "why", "how",
        "create", "generate", "write", "draft", "suggest", "recommend",
        "compare", "difference", "relationship", "pattern",
        "meaning", "interpret", "opinion", "thought",
        "translate", "paraphrase", "rewrite",
        "calculate", "math", "formula",
        "code", "program", "algorithm",
        "research", "study", "investigate",
        "pros", "cons", "advantages", "disadvantages",
        "analyse", // UK spelling
        "摘要", "总结", "解释", "为什么", "如何", "创建", "生成", "撰写", 
        "建议", "推荐", "比较", "关系", "含义", "翻译", "改写", "计算", 
        "代码", "研究", "优点", "缺点", "分析",
    }
    
    for _, keyword := range complexKeywords {
        if strings.Contains(lowerText, strings.ToLower(keyword)) {
            return true
        }
    }
    
    // Longer requests (more than 20 words) are often complex
    words := strings.Fields(text)
    if len(words) > 20 {
        return true
    }
    
    return false
}

// handleSimpleRequest handles simple requests with local logic
func (rs *RouteService) handleSimpleRequest(text string) (string, error) {
    lowerText := strings.ToLower(text)
    
    // Handle simple requests
    if strings.Contains(lowerText, "hello") || strings.Contains(lowerText, "hi") || 
       strings.Contains(lowerText, "你好") || strings.Contains(lowerText, "您好") {
        return "Hello! I'm Robert (罗伯特), your AI assistant. How can I help you today?", nil
    }
    
    if strings.Contains(lowerText, "thank") || strings.Contains(lowerText, "谢谢") {
        return "You're welcome! Let me know if you need any further assistance.", nil
    }
    
    if strings.Contains(lowerText, "name") {
        if strings.Contains(lowerText, "my name") {
            return "I don't have access to personal information like names unless you've shared that with me previously.", nil
        }
        return "I am Robert (罗伯特), an AI assistant designed to help with various tasks.", nil
    }
    
    if strings.Contains(lowerText, "help") || strings.Contains(lowerText, "帮助") {
        return "I can help with many tasks including:\n" +
               "- Answering questions\n" +
               "- Analyzing documents\n" +
               "- Processing files (PDF, Word, images, audio)\n" +
               "- Writing and editing text\n" +
               "- Converting file formats\n" +
               "Just send me a file or ask me a question!", nil
    }
    
    // If no simple handling applies, delegate to AI service anyway
    utils.LogInfo("Simple request falling back to AI", map[string]interface{}{
        "request": text,
    })
    return rs.aiService.ProcessText(text)
}