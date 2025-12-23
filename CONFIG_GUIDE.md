# 配置文件使用指南

## 📝 快速开始

### 1. 复制配置文件

```bash
cp config.example.yaml config.yaml
```

### 2. 编辑配置文件

```bash
nano config.yaml
# 或使用你喜欢的编辑器
vim config.yaml
code config.yaml
```

### 3. 填写 Gemini API Key

在 `config.yaml` 中找到以下部分：

```yaml
gemini:
  api_key: "your-gemini-api-key-here"  # 替换成你的真实 API Key
  model: "gemini-pro"
  enabled: true
```

### 4. 启动服务

```bash
go run main.go
```

## 📋 完整配置说明

### config.yaml 配置文件结构

```yaml
# 服务器配置
server:
  port: 8080  # 服务器监听端口，可以改成任何可用端口

# Gemini AI 配置
gemini:
  api_key: ""              # Gemini API Key（必填）
  model: "gemini-pro"      # 使用的模型
  enabled: true            # 是否启用 AI
```

## 🔑 获取 Gemini API Key

### 步骤 1：访问 Google AI Studio

打开浏览器访问：https://makersuite.google.com/app/apikey

### 步骤 2：登录

使用你的 Google 账号登录

### 步骤 3：创建 API Key

1. 点击 **"Create API Key"** 按钮
2. 选择一个项目（或创建新项目）
3. 等待 API Key 生成
4. 点击复制按钮复制 API Key

### 步骤 4：填入配置文件

打开 `config.yaml`，将 API Key 粘贴进去：

```yaml
gemini:
  api_key: "AIzaSyC..."  # 粘贴你复制的 API Key
```

## 🎛️ 配置选项详解

### Server 配置

| 参数 | 类型 | 默认值 | 说明 |
|-----|------|-------|------|
| `port` | int | 8080 | HTTP 服务器端口 |

**示例：**
```yaml
server:
  port: 3000  # 使用 3000 端口
```

### Gemini 配置

| 参数 | 类型 | 默认值 | 说明 |
|-----|------|-------|------|
| `api_key` | string | "" | Gemini API Key（必需） |
| `model` | string | "gemini-pro" | 使用的 AI 模型 |
| `enabled` | bool | true | 是否启用 Gemini |

#### 可用模型

| 模型名称 | 特点 | 适用场景 |
|---------|------|---------|
| `gemini-pro` | 通用模型 | 默认选择，适合大多数场景 |
| `gemini-1.5-pro` | 更强大 | 复杂问题，长文本处理 |
| `gemini-1.5-flash` | 速度快 | 需要快速响应 |

**示例：**
```yaml
gemini:
  api_key: "AIzaSyC..."
  model: "gemini-1.5-pro"  # 使用更强大的模型
  enabled: true
```

## 📚 配置示例

### 示例 1：基础配置

```yaml
server:
  port: 8080

gemini:
  api_key: "AIzaSyC..."
  model: "gemini-pro"
  enabled: true
```

### 示例 2：自定义端口

```yaml
server:
  port: 3000  # 使用 3000 端口

gemini:
  api_key: "AIzaSyC..."
  model: "gemini-pro"
  enabled: true
```

### 示例 3：使用高级模型

```yaml
server:
  port: 8080

gemini:
  api_key: "AIzaSyC..."
  model: "gemini-1.5-pro"  # 更强大的模型
  enabled: true
```

### 示例 4：禁用 AI（仅使用本地问答库）

```yaml
server:
  port: 8080

gemini:
  api_key: ""
  model: "gemini-pro"
  enabled: false  # 禁用 AI
```

## ⚠️ 安全提示

### 1. 保护你的 API Key

**❌ 不要：**
- 将 `config.yaml` 提交到 Git
- 在公开场合分享配置文件
- 在代码中硬编码 API Key

**✅ 要：**
- 使用 `.gitignore` 忽略 `config.yaml`
- 妥善保管你的 API Key
- 定期更换 API Key

### 2. Git 配置

`config.yaml` 已经在 `.gitignore` 中，不会被提交：

```bash
# .gitignore
config.yaml  # 真实配置不会被提交
```

只有 `config.example.yaml` 会被提交（不包含真实 API Key）。

## 🔧 故障排查

### 问题 1：配置文件不存在

```
❌ 加载配置文件失败: open config.yaml: no such file or directory
```

**解决：**
```bash
cp config.example.yaml config.yaml
```

### 问题 2：配置文件格式错误

```
❌ 加载配置文件失败: yaml: unmarshal errors
```

**解决：**
1. 检查 YAML 格式是否正确
2. 确保缩进使用空格（不是 Tab）
3. 参考 `config.example.yaml` 的格式

### 问题 3：API Key 无效

```
⚠️  Gemini AI 未启用，将使用本地问答库
```

**解决：**
1. 检查 `api_key` 是否正确填写
2. 确认 API Key 未过期
3. 访问 Google AI Studio 重新生成

### 问题 4：端口被占用

```
listen tcp :8080: bind: address already in use
```

**解决：**
修改配置文件中的端口：
```yaml
server:
  port: 8081  # 改成其他可用端口
```

## 📖 推荐工作流

### 开发环境

1. 复制示例配置：
```bash
cp config.example.yaml config.yaml
```

2. 填入测试用的 API Key

3. 启动服务：
```bash
go run main.go
```

### 生产环境

1. 在服务器上创建 `config.yaml`

2. 使用生产环境的配置：
```yaml
server:
  port: 80  # 或 443 for HTTPS

gemini:
  api_key: "生产环境的APIKey"
  model: "gemini-1.5-pro"
  enabled: true
```

3. 使用 systemd 或其他方式管理服务

## 🎉 完成

配置完成后，你应该看到类似输出：

```
🤖 QA Robot 问答机器人
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
✅ Gemini AI 已启用
   模型: gemini-pro
🚀 服务启动在 http://localhost:8080
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
```

现在可以开始使用你的 AI 问答机器人了！🚀

