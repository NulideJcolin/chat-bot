# 集成 Google Gemini AI 配置指南

## 🎯 为什么选择 Gemini？

Google Gemini 是一个强大且易用的 AI 模型：

- ✅ **免费额度充足**：每分钟 60 次请求（免费版）
- ✅ **API 简单易用**：接口设计友好
- ✅ **多语言支持**：对中文友好
- ✅ **快速响应**：延迟低，速度快
- ✅ **无需信用卡**：免费 API Key 即可使用

## 📝 第一步：获取 Gemini API Key

### 1. 访问 Google AI Studio

https://makersuite.google.com/app/apikey

或

https://aistudio.google.com/app/apikey

### 2. 登录 Google 账号

使用你的 Google 账号登录

### 3. 创建 API Key

- 点击 "Get API Key" 或 "Create API Key"
- 选择现有项目或创建新项目
- 复制生成的 API Key

**重要**：妥善保管你的 API Key，不要分享给他人

### 4. 免费额度

Gemini API 免费额度：
- ✅ **每分钟 60 个请求**
- ✅ **每天 1,500 个请求**
- ✅ **每月 1,500,000 个免费 tokens**

足够个人和小型项目使用！

## 🔧 第二步：配置 API Key

### 方式1：临时设置（推荐开发测试）

```bash
export GEMINI_API_KEY="AIzaSy..."
go run main.go
```

### 方式2：永久设置（推荐）

**macOS/Linux (使用 zsh):**
```bash
echo 'export GEMINI_API_KEY="AIzaSy..."' >> ~/.zshrc
source ~/.zshrc
```

**macOS/Linux (使用 bash):**
```bash
echo 'export GEMINI_API_KEY="AIzaSy..."' >> ~/.bashrc
source ~/.bashrc
```

### 方式3：使用环境变量文件

创建 `.env` 文件（记得添加到 .gitignore）：
```bash
# .env
GEMINI_API_KEY=AIzaSy...
GEMINI_MODEL=gemini-pro
SERVER_PORT=8080
```

## 🚀 第三步：启动服务

```bash
cd /Users/jiakailin/go_project/QARobot

# 设置 API Key
export GEMINI_API_KEY="你的API密钥"

# 启动服务
go run main.go
```

看到以下输出表示成功：
```
✅ Gemini AI 已启用 (模型: gemini-pro)
问答机器人服务启动在 http://localhost:8080
```

## 🧪 第四步：测试 AI 问答

### 测试 1：基本问答

```bash
curl -X POST http://localhost:8080/api/qa/ask \
  -H "Content-Type: application/json" \
  -d '{"question":"你好，请介绍一下自己"}'
```

### 测试 2：专业知识

```bash
curl -X POST http://localhost:8080/api/qa/ask \
  -H "Content-Type: application/json" \
  -d '{"question":"请解释什么是 Go 语言的 goroutine？"}'
```

### 测试 3：编程问题

```bash
curl -X POST http://localhost:8080/api/qa/ask \
  -H "Content-Type: application/json" \
  -d '{"question":"如何在 Go 中实现单例模式？"}'
```

### 测试 4：中文对话

```bash
curl -X POST http://localhost:8080/api/qa/ask \
  -H "Content-Type: application/json" \
  -d '{"question":"帮我写一首关于编程的诗"}'
```

### 返回示例

```json
{
  "success": true,
  "message": "查询成功",
  "data": {
    "question": "请解释什么是 Go 语言的 goroutine？",
    "answer": "Goroutine 是 Go 语言中的轻量级线程...",
    "matched": true,
    "answer_source": "gemini_ai"
  }
}
```

## 🎛️ 可用模型

你可以通过环境变量选择不同的模型：

| 模型名称 | 特点 | 推荐场景 |
|---------|------|---------|
| `gemini-pro` | 通用模型，均衡性能 | 默认选择，适合大多数场景 |
| `gemini-pro-vision` | 支持图像理解 | 需要分析图片时 |
| `gemini-1.5-pro` | 更强大的新版本 | 复杂任务 |
| `gemini-1.5-flash` | 更快速的轻量版 | 需要快速响应时 |

设置模型：
```bash
export GEMINI_MODEL="gemini-1.5-pro"
```

## 🔄 智能降级机制

系统会自动处理不同情况：

```
用户提问
    ↓
有 Gemini API Key？
    ↓
  是 ↓     否 ↓
    ↓         ↓
Gemini AI   本地问答库
    ↓
调用成功？
    ↓
  是 ↓     否 ↓
    ↓         ↓
返回AI答案  降级到本地
```

## 💰 费用说明

### 免费版（足够个人使用）
- ✅ 每分钟 60 个请求
- ✅ 每天 1,500 个请求  
- ✅ 每月 1,500,000 tokens
- ✅ 完全免费，无需信用卡

### 付费版（企业级）
如果需要更高配额，可以升级：
- 每分钟 360+ 请求
- 按使用量付费
- 价格较 OpenAI 更低

## ⚙️ 高级配置

### 1. 自定义端口

```bash
export SERVER_PORT="3000"
```

### 2. 使用代理（如需要）

```bash
export HTTP_PROXY="http://127.0.0.1:7890"
export HTTPS_PROXY="http://127.0.0.1:7890"
```

### 3. 调整超时时间

编辑 `service/gemini_service.go`：
```go
client: &http.Client{
    Timeout: 60 * time.Second,  // 改为 60 秒
}
```

## ⚠️ 常见问题

### 问题 1：API Key 无效
```json
{"error": {"code": 400, "message": "API key not valid"}}
```
**解决方案**：
1. 检查 API Key 是否正确复制
2. 确认 API Key 未过期
3. 重新生成 API Key

### 问题 2：配额超限
```json
{"error": {"code": 429, "message": "Resource has been exhausted"}}
```
**解决方案**：
1. 等待一分钟后重试（免费版每分钟 60 次）
2. 升级到付费版
3. 实现请求限流

### 问题 3：未检测到 API Key
```
⚠️  Gemini AI 未启用，将使用本地问答库
```
**解决方案**：
```bash
# 检查环境变量
echo $GEMINI_API_KEY

# 如果为空，重新设置
export GEMINI_API_KEY="你的密钥"

# 重启服务
go run main.go
```

### 问题 4：网络连接失败
```
请求失败: dial tcp: lookup generativelanguage.googleapis.com
```
**解决方案**：
1. 检查网络连接
2. 如果在国内，可能需要配置代理
3. 尝试使用其他网络环境

### 问题 5：响应为空
```
未获取到有效响应
```
**解决方案**：
1. 检查问题是否符合内容政策
2. 尝试更换模型版本
3. 查看完整错误日志

## 🎉 完成！

现在你的问答机器人已经集成了 Google Gemini AI！

### 测试建议

试试这些有趣的问题：

**技术问题：**
- "如何优化 Go 程序的性能？"
- "解释一下 RESTful API 的设计原则"
- "什么是微服务架构？"

**创意问题：**
- "帮我想一个项目的名字"
- "写一段励志的话"
- "推荐一些编程学习资源"

**实用问题：**
- "如何调试 Go 程序？"
- "数据库索引是如何工作的？"
- "Git 常用命令有哪些？"

## 📚 参考资源

- [Gemini API 官方文档](https://ai.google.dev/docs)
- [API Key 管理页面](https://makersuite.google.com/app/apikey)
- [价格和配额说明](https://ai.google.dev/pricing)
- [示例代码库](https://github.com/google/generative-ai-go)

## 🆘 需要帮助？

如果遇到问题：
1. 查看终端输出的错误信息
2. 检查 API Key 和网络配置
3. 参考本文档的故障排查部分
4. 查看 Gemini API 官方文档

祝使用愉快！🚀

