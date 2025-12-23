# QA Robot - 问答机器人

一个用Go语言编写的简单问答机器人后端服务。

## 功能特性

- ✅ RESTful API接口
- ✅ 基于关键词的智能问答匹配
- ✅ 支持动态添加问答对
- ✅ 预置常见问答库
- ✅ 并发安全

## 技术栈

- Go 1.21+
- Gorilla Mux (路由)

## 项目结构

```
QARobot/
├── main.go              # 主入口文件
├── go.mod              # 依赖管理
├── models/             # 数据模型
│   └── qa.go
├── service/            # 业务逻辑
│   └── qa_service.go
└── handlers/           # HTTP处理器
    └── qa_handler.go
```

## 安装和运行

### 1. 安装依赖

```bash
go mod download
```

### 2. 运行服务

```bash
go run main.go
```

服务将在 `http://localhost:8080` 启动

## API接口

### 1. 健康检查

**GET** `/api/health`

响应：
```json
{
  "success": true,
  "message": "问答机器人服务正常运行"
}
```

### 2. 提问

**POST** `/api/qa/ask`

请求体：
```json
{
  "question": "你好"
}
```

响应：
```json
{
  "success": true,
  "message": "查询成功",
  "data": {
    "question": "你好",
    "answer": "你好！我是问答机器人，有什么可以帮助你的吗？",
    "matched": true
  }
}
```

### 3. 获取所有问题

**GET** `/api/qa/questions`

响应：
```json
{
  "success": true,
  "message": "获取成功",
  "data": [
    {
      "id": 1,
      "question": "你好",
      "answer": "你好！我是问答机器人，有什么可以帮助你的吗？",
      "keywords": ["你好", "您好", "hi", "hello"]
    }
  ]
}
```

### 4. 添加新问题

**POST** `/api/qa/add`

请求体：
```json
{
  "question": "Go语言是什么？",
  "answer": "Go是Google开发的一种静态类型、编译型编程语言。",
  "keywords": ["go", "golang", "语言"]
}
```

响应：
```json
{
  "success": true,
  "message": "添加成功",
  "data": {
    "id": 6,
    "question": "Go语言是什么？",
    "answer": "Go是Google开发的一种静态类型、编译型编程语言。",
    "keywords": ["go", "golang", "语言"]
  }
}
```

## 测试示例

### 使用 curl 测试

```bash
# 健康检查
curl http://localhost:8080/api/health

# 提问
curl -X POST http://localhost:8080/api/qa/ask \
  -H "Content-Type: application/json" \
  -d '{"question":"你好"}'

# 获取所有问题
curl http://localhost:8080/api/qa/questions

# 添加新问题
curl -X POST http://localhost:8080/api/qa/add \
  -H "Content-Type: application/json" \
  -d '{"question":"Go语言是什么？","answer":"Go是Google开发的一种静态类型、编译型编程语言。","keywords":["go","golang"]}'
```

## 匹配逻辑

问答机器人使用以下策略匹配答案：

1. **精确匹配**：首先尝试与问题库中的问题进行完全匹配
2. **关键词匹配**：如果没有精确匹配，则通过关键词进行模糊匹配
3. **默认回复**：如果都不匹配，返回默认的未知答案提示

## 扩展建议

- 集成数据库（如MySQL、PostgreSQL）持久化存储问答数据
- 添加用户认证和授权
- 实现更智能的NLP问答匹配
- 接入第三方AI API（如OpenAI、文心一言等）
- 添加日志记录和监控
- 支持多语言
- 添加问答分类和标签

## License

MIT

