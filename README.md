# Clawdbot Lark Integration

企业级飞书机器人集成，支持智能文件处理和文本交互。

## 架构特性

- 智能路由：简单任务本地处理，复杂任务AI处理
- 企业级安全：多重验证和权限控制
- 文件操作：支持多种格式的智能文件处理
- 双模式支持：支持Webhook模式和长连接模式
- 可扩展：插件化设计，易于功能扩展

## 快速开始

```bash
# 安装依赖
go mod tidy

# 配置环境变量
cp .env.example .env
# 编辑 .env 文件填入你的配置

# 启动服务
go run main.go
```

## 配置说明

环境变量配置：
- `APP_ID`: 飞书应用ID
- `APP_SECRET`: 飞书应用密钥
- `VERIFICATION_TOKEN`: 验证token
- `CLAWDBOT_API_URL`: Clawdbot API地址
- `CLAWDBOT_API_KEY`: Clawdbot API密钥
- `PORT`: 服务端口，默认3000
- `ENABLE_LONG_CONNECTION`: 是否启用长连接模式 (true/false)，默认true
- `EVENT_ENABLED`: 是否启用事件监听，默认true

## 运行模式

### 长连接模式 (推荐)
- 更稳定的连接
- 不需要公网IP和域名
- 实时消息推送
- 设置 `ENABLE_LONG_CONNECTION=true`

### Webhook模式
- 传统的回调模式
- 需要公网IP和域名
- 设置 `ENABLE_LONG_CONNECTION=false`

## API接口

- `GET /health` - 健康检查接口
- `POST /api/file/process` - 文件处理接口
- `POST /webhook` - 飞书回调接口 (仅在Webhook模式下启用)

## 项目结构

```
clawdbot-lark-integration/
├── main.go                      # 主入口文件
├── handlers/                    # 请求处理器
│   ├── webhook.go               # 飞书回调处理
│   ├── file.go                  # 文件处理
│   └── health.go                # 健康检查
├── services/                    # 业务服务
│   ├── lark_service.go          # 飞书服务 (SDK)
│   ├── ai_service.go            # AI服务
│   ├── file_service.go          # 文件服务
│   ├── route_service.go         # 路由服务
│   └── long_connection_service.go # 长连接服务
├── utils/                       # 工具函数
│   ├── logger.go                # 日志工具
│   └── validation.go            # 验证工具
├── config/                      # 配置管理
│   └── config.go
├── middleware/                  # 中间件
│   └── auth_middleware.go
├── models/                      # 数据模型
│   └── types.go
├── scripts/                     # 脚本文件
│   └── file_handlers/           # 文件处理脚本
├── deploy.sh                    # 部署脚本
├── .env.example                 # 环境变量示例
├── .gitignore
├── go.mod
├── go.sum
├── README.md
├── LARK_SETUP_GUIDE.md          # 飞书配置指南
├── CHECKLIST.md                 # 配置清单
└── DEPENDENCIES.md              # 依赖说明
```