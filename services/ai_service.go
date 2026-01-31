package services

import (
    "bytes"
    "encoding/json"
    "fmt"
    "io"
    "mime/multipart"
    "net/http"
    "os"
    "os/exec"
    "path/filepath"
    "strings"
    "time"
    
    "clawdbot-lark-integration/config"
    "clawdbot-lark-integration/models"
    "clawdbot-lark-integration/utils"
)

// AIService handles interactions with the AI model
type AIService struct {
    client *http.Client
    config *config.Config
}

func NewAIService(conf *config.Config) *AIService {
    return &AIService{
        client: &http.Client{Timeout: 120 * time.Second},
        config: conf,
    }
}

// ProcessText sends text to Clawdbot for processing
func (as *AIService) ProcessText(text string) (string, error) {
    payload := map[string]interface{}{
        "message": text,
        "model": "minimax/MiniMax-M2.1", // Use the same model as clawdbot
    }

    payloadBytes, err := json.Marshal(payload)
    if err != nil {
        return "", err
    }

    req, err := http.NewRequest("POST", as.config.ClawdbotAPIURL, bytes.NewBuffer(payloadBytes))
    if err != nil {
        return "", err
    }

    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Authorization", "Bearer "+as.config.ClawdbotAPIKey)

    resp, err := as.client.Do(req)
    if err != nil {
        return "", err
    }
    defer resp.Body.Close()

    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return "", err
    }

    if resp.StatusCode != 200 {
        return "", fmt.Errorf("AI service returned error: %d, body: %s", resp.StatusCode, string(body))
    }

    // Parse the response
    var result map[string]interface{}
    if err := json.Unmarshal(body, &result); err != nil {
        return "", err
    }

    // Extract the response text (this depends on your Clawdbot API response format)
    if content, ok := result["response"].(string); ok {
        return content, nil
    } else if data, ok := result["data"].(map[string]interface{}); ok {
        if content, ok := data["content"].(string); ok {
            return content, nil
        }
    }

    return string(body), nil // fallback to returning the raw response
}

// ProcessFile intelligently routes file processing based on complexity
func (as *AIService) ProcessFile(filePath string, operation string) (string, error) {
    // Determine if this is a simple or complex operation
    isComplex := as.isComplexOperation(filePath, operation)
    
    if isComplex {
        // Use AI model for complex operations
        return as.processComplexFile(filePath, operation)
    } else {
        // Use local scripts for simple operations
        return as.processSimpleFile(filePath, operation)
    }
}

// isComplexOperation determines if the operation requires AI processing
func (as *AIService) isComplexOperation(filePath string, operation string) bool {
    // Complex operations that require AI:
    // - Content analysis, summarization, generation
    // - Multi-file processing
    // - Format conversion requiring content understanding
    // - Operations on large files (>10MB)
    
    // Simple operations that can be handled locally:
    // - Basic format conversion
    // - Text extraction
    // - File compression/decompression
    
    // For now, let's define some heuristics
    complexOperations := []string{
        "summarize", "analyze", "generate", "translate", "rewrite", 
        "format", "convert_with_content_understanding", "extract_insights",
    }
    
    for _, op := range complexOperations {
        if strings.Contains(strings.ToLower(operation), strings.ToLower(op)) {
            return true
        }
    }
    
    // Check file size - large files likely need AI processing
    fileInfo, err := os.Stat(filePath)
    if err != nil {
        // If we can't stat the file, assume it's simple
        return false
    }
    
    // Files larger than 10MB are considered complex
    if fileInfo.Size() > 10*1024*1024 {
        return true
    }
    
    return false
}

// processComplexFile uses AI model for complex file operations
func (as *AIService) processComplexFile(filePath string, operation string) (string, error) {
    // Read the file content
    content, err := os.ReadFile(filePath)
    if err != nil {
        return "", err
    }
    
    // Prepare a detailed prompt for the AI
    prompt := fmt.Sprintf(
        "Please %s the following file content. The file is '%s'. Operation requested: %s.\n\nFile content:\n%s",
        operation,
        filepath.Base(filePath),
        operation,
        string(content),
    )
    
    // Send to AI for processing
    result, err := as.ProcessText(prompt)
    if err != nil {
        return "", err
    }
    
    return result, nil
}

// processSimpleFile uses local scripts for simple file operations
func (as *AIService) processSimpleFile(filePath string, operation string) (string, error) {
    // Based on the operation, call the appropriate local script
    scriptDir := "scripts/file_handlers"
    
    switch {
    case strings.Contains(strings.ToLower(operation), "convert"):
        return as.runLocalScript(filepath.Join(scriptDir, "convert_file.sh"), filePath)
    case strings.Contains(strings.ToLower(operation), "extract"):
        return as.runLocalScript(filepath.Join(scriptDir, "extract_text.sh"), filePath)
    case strings.Contains(strings.ToLower(operation), "compress"):
        return as.runLocalScript(filepath.Join(scriptDir, "compress_file.sh"), filePath)
    case strings.Contains(strings.ToLower(operation), "ocr"):
        return as.runLocalScript(filepath.Join(scriptDir, "ocr_image.sh"), filePath)
    case strings.Contains(strings.ToLower(operation), "transcribe"):
        return as.runLocalScript(filepath.Join(scriptDir, "transcribe_audio.sh"), filePath)
    default:
        // Default to a generic handler
        return as.runLocalScript(filepath.Join(scriptDir, "generic_handler.sh"), filePath)
    }
}

// runLocalScript executes a local script to handle file operations
func (as *AIService) runLocalScript(scriptPath string, filePath string) (string, error) {
    // Check if the script exists
    if _, err := os.Stat(scriptPath); os.IsNotExist(err) {
        // If the specific script doesn't exist, try to create a generic one
        utils.LogInfo("Creating generic handler script", map[string]interface{}{
            "script_path": scriptPath,
        })
        
        // Create a default script based on file extension
        ext := strings.ToLower(filepath.Ext(filePath))
        var scriptContent string
        
        switch ext {
        case ".pdf":
            scriptContent = `#!/bin/bash
# PDF processing script
file_path=$1
echo "Processing PDF: $file_path"
pdftotext "$file_path" "${file_path%.*}.txt" 2>/dev/null
if [ $? -eq 0 ]; then
    echo "PDF converted to text successfully"
else
    echo "Could not process PDF with pdftotext, using fallback method"
fi
`
        case ".jpg", ".jpeg", ".png", ".gif":
            scriptContent = `#!/bin/bash
# Image processing script
file_path=$1
echo "Processing image: $file_path"
# Placeholder for OCR functionality
echo "Image file detected: $file_path"
`
        case ".mp3", ".wav", ".m4a":
            scriptContent = `#!/bin/bash
# Audio processing script
file_path=$1
echo "Processing audio: $file_path"
# Placeholder for audio transcription
echo "Audio file detected: $file_path"
`
        default:
            scriptContent = `#!/bin/bash
# Generic file processing script
file_path=$1
echo "Processing file: $file_path"
# Return basic file info
echo "File: $(basename "$file_path")"
echo "Size: $(du -h "$file_path" | cut -f1)"
`
        }
        
        // Ensure the script directory exists
        dir := filepath.Dir(scriptPath)
        if err := os.MkdirAll(dir, 0755); err != nil {
            return "", err
        }
        
        // Write the script
        if err := os.WriteFile(scriptPath, []byte(scriptContent), 0755); err != nil {
            return "", err
        }
    }
    
    // Execute the script
    cmd := exec.Command("/bin/bash", scriptPath, filePath)
    output, err := cmd.CombinedOutput()
    if err != nil {
        return "", fmt.Errorf("script execution failed: %v, output: %s", err, string(output))
    }
    
    return string(output), nil
}