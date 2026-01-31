# 飞书应用配置清单及凭证表（长连接模式）

## 应用基本信息
- **应用名称**: 罗伯特助理 (Robert Assistant)
- **应用描述**: AI 驱动的智能助理，支持文件处理和智能问答
- **应用类别**: 企业自建应用
- **开发方式**: 自建

## 必需配置项

### 1. 应用凭证
请在飞书开放平台的"凭证与基础信息"页面获取并填入：

| 项目 | 配置文件字段 | 状态 |
|------|-------------|------|
| App ID | APP_ID | [ ] 待填入 |
| App Secret | APP_SECRET | [ ] 待填入 |
| Verification Token | VERIFICATION_TOKEN | [ ] 待填入 |
| Encrypt Key (可选) | ENCRYPT_KEY | [ ] 待填入 |

### 2. 服务器配置（长连接模式）
| 项目 | 建议值 | 说明 |
|------|--------|------|
| 长连接模式 | ENABLE_LONG_CONNECTION=true | 在 .env 文件中设置 |
| 端口 | 8080 | 可根据需要修改 |
| IP 白名单 | 服务器公网 IP | 在飞书开放平台配置 |

### 3. 必需权限清单
请在"权限管理"页面勾选以下权限：

- [ ] `im:message:send` - 发送消息
- [ ] `im:message:read` - 读取消息
- [ ] `user:read` - 获取用户信息
- [ ] `drive:drive:readonly` - 读取云空间文件
- [ ] `drive:drive:apply` - 申请云空间权限

### 4. 必需事件订阅（长连接模式）
请在"事件订阅"页面：

- [ ] 选择"长连接"作为订阅方式（而非Webhook）
- [ ] 添加事件 `im.message.receive_v1` - 接收用户消息
- [ ] 添加事件 `im.message.message_read_v1` - 消息已读通知
- [ ] **无需配置请求网址**（因为使用长连接模式）

### 5. 机器人配置
- [ ] 开启机器人能力
- [ ] 设置机器人名称：罗伯特 (Robert)
- [ ] 设置机器人描述：AI 驱动的智能助理
- [ ] 配置机器人可见范围

## 配置完成后验证清单

- [ ] 服务器服务已启动
- [ ] 长连接服务正常运行
- [ ] 机器人可正常接收消息
- [ ] 机器人可正常回复消息
- [ ] 文件上传/下载功能正常
- [ ] AI 处理功能正常
- [ ] 日志记录正常

## 部署命令参考

```bash
# 1. 进入服务目录
cd /opt/clawbot-lark

# 2. 编辑配置文件
sudo nano .env

# 3. 确保配置为长连接模式
# ENABLE_LONG_CONNECTION=true
# EVENT_ENABLED=true

# 4. 启动服务
sudo systemctl enable clawbot-lark
sudo systemctl start clawbot-lark

# 5. 检查服务状态
sudo systemctl status clawbot-lark

# 6. 查看实时日志
sudo journalctl -u clawbot-lark -f
```

---
使用此清单可确保配置过程完整无遗漏。
注意：在长连接模式下，无需配置Webhook URL，只需配置应用凭证即可。