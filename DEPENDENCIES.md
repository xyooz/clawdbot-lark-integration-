# Dependencies for Clawdbot Lark Integration

## Go Modules
- github.com/gin-gonic/gin: v1.9.1 - Web framework
- github.com/bytedance/sonic: v1.9.1 - JSON library
- github.com/gorilla/websocket: v1.5.0 - WebSocket support
- golang.org/x/oauth2: v0.10.0 - OAuth2 support
- github.com/go-playground/validator/v10: v10.15.0 - Validation
- github.com/sirupsen/logrus: v1.9.3 - Logging

## System Dependencies
- pdftotext: Part of poppler-utils, for PDF text extraction
- tesseract: For OCR (optical character recognition)
- pandoc: For document format conversion
- antiword: For extracting text from Word documents (.doc)
- docx2txt: For extracting text from Word documents (.docx)
- ffmpeg: For audio/video processing

## Installation Commands (Ubuntu/Debian)
```bash
sudo apt-get update
sudo apt-get install -y poppler-utils tesseract-ocr pandoc antiword ffmpeg python3-docx2txt
```

## Installation Commands (CentOS/RHEL)
```bash
sudo yum install -y poppler-utils tesseract pandoc antiword ffmpeg
# For docx2txt: pip3 install docx2txt
```

## Installation Commands (macOS)
```bash
brew install poppler tesseract pandoc ffmpeg
# For antiword: brew install antiword
```