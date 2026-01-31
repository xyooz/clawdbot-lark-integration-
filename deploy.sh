#!/bin/bash

# Deploy script for Clawdbot Lark Integration

set -e  # Exit on any error

echo "🚀 Starting deployment of Clawdbot Lark Integration..."

# Check if running as root
if [[ $EUID -eq 0 ]]; then
   echo "⚠️  This script should not be run as root"
   exit 1
fi

# Variables
SERVICE_NAME="clawbot-lark"
SERVICE_DIR="/opt/$SERVICE_NAME"
BACKUP_DIR="/opt/${SERVICE_NAME}_backup_$(date +%Y%m%d_%H%M%S)"

# Create service directory
echo "📁 Creating service directory..."
sudo mkdir -p $SERVICE_DIR

# Backup existing installation if it exists
if [ -d "/opt/$SERVICE_NAME" ] && [ "$(ls -A /opt/$SERVICE_NAME)" ]; then
    echo "🔄 Backing up existing installation..."
    sudo cp -r /opt/$SERVICE_NAME $BACKUP_DIR
    echo "Backup created at $BACKUP_DIR"
fi

# Copy the application files
echo "📦 Copying application files..."
sudo cp -r /root/clawd/lark_integration/* $SERVICE_DIR/

# Create a dedicated user for the service
if ! id "$SERVICE_NAME" &>/dev/null; then
    echo "👤 Creating service user..."
    sudo useradd -r -s /bin/false $SERVICE_NAME
fi

# Set proper ownership and permissions
echo "🔒 Setting permissions..."
sudo chown -R $SERVICE_NAME:$SERVICE_NAME $SERVICE_DIR
# Find and remove any .go files that shouldn't be executable, but make the final binary executable
sudo find $SERVICE_DIR -name "*.go" -exec chmod 644 {} \;
sudo chmod +x $SERVICE_DIR/deploy.sh

# Build the Go application
echo "🔨 Building Go application..."
cd $SERVICE_DIR
export GOPATH=$(go env GOPATH)
sudo -u $SERVICE_NAME go build -o lark_integration .

# Create systemd service file
echo "⚙️  Creating systemd service..."
sudo tee /etc/systemd/system/$SERVICE_NAME.service > /dev/null <<EOF
[Unit]
Description=Clawbot Lark Integration Service
After=network.target

[Service]
Type=simple
User=$SERVICE_NAME
Group=$SERVICE_NAME
WorkingDirectory=$SERVICE_DIR
ExecStart=$SERVICE_DIR/lark_integration
Restart=always
RestartSec=5
Environment=PORT=8080
Environment=ENABLE_LONG_CONNECTION=true

# Security settings
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true

[Install]
WantedBy=multi-user.target
EOF

# Reload systemd
echo "🔄 Reloading systemd..."
sudo systemctl daemon-reload

# Create environment file
echo "📝 Creating environment configuration..."
sudo tee $SERVICE_DIR/.env > /dev/null <<EOF
# Lark App Configuration
APP_ID=YOUR_LARK_APP_ID_HERE
APP_SECRET=YOUR_LARK_APP_SECRET_HERE
VERIFICATION_TOKEN=YOUR_VERIFICATION_TOKEN_HERE
ENCRYPT_KEY=YOUR_ENCRYPT_KEY_HERE

# Server Configuration
PORT=8080

# Long Connection Mode (Recommended)
# Set to true to use long connection mode, false to use webhook mode
ENABLE_LONG_CONNECTION=true
EVENT_ENABLED=true

# Clawdbot API Configuration
CLAWDBOT_API_URL=http://localhost:18789/api/chat
CLAWDBOT_API_KEY=default_key

# Security Configuration
ALLOWED_IPS=127.0.0.1,::1
RATE_LIMIT=100
EOF

echo "✅ Deployment completed!"
echo ""
echo "📋 Next steps:"
echo "1. Edit the configuration file:"
echo "   sudo nano $SERVICE_DIR/.env"
echo ""
echo "2. Fill in your Lark app credentials in the .env file"
echo ""
echo "3. Enable and start the service:"
echo "   sudo systemctl enable $SERVICE_NAME"
echo "   sudo systemctl start $SERVICE_NAME"
echo ""
echo "4. Check service status:"
echo "   sudo systemctl status $SERVICE_NAME"
echo ""
echo "5. View logs:"
echo "   sudo journalctl -u $SERVICE_NAME -f"
echo ""
echo "🌐 Service Information:"
echo "   Running in Long Connection Mode (recommended)"
echo "   Health check: http://your-server-ip:8080/health"
echo "   File processing: POST http://your-server-ip:8080/api/file/process"
echo ""
echo "⚠️  Remember to configure your Lark app for Long Connection Mode!"
echo "   In Lark Developer Console:"
echo "   - Enable Long Connection Mode"
echo "   - No need to configure webhook URL in Long Connection Mode"
echo "   - Only need to configure app credentials in .env file"