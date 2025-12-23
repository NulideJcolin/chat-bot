# 快速开始指南

## 第一步：安装依赖

```bash
make deps
```

或者

```bash
go mod download
```

## 第二步：运行服务

### 方式1：直接运行（推荐用于开发）

```bash
make run
```

或者

```bash
go run main.go
```

### 方式2：编译后运行（推荐用于生产）

```bash
make build
./qarobot
```

## 第三步：测试API

服务启动后，你可以使用以下方式测试：

### 1. 使用测试脚本（需要安装jq）

在新的终端窗口中运行：

```bash
make test
```

或者

```bash
./test_api.sh
```

### 2. 使用curl手动测试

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
  -d '{"question":"什么是REST?","answer":"REST是一种软件架构风格","keywords":["rest","api"]}'
```

### 3. 使用Postman或其他API测试工具

导入以下端点：

- GET `http://localhost:8080/api/health` - 健康检查
- POST `http://localhost:8080/api/qa/ask` - 提问
- GET `http://localhost:8080/api/qa/questions` - 获取所有问题
- POST `http://localhost:8080/api/qa/add` - 添加问题

## 预置问题列表

启动后，系统已经包含以下预置问题：

1. "你好" - 欢迎消息
2. "你叫什么名字？" - 介绍机器人
3. "你能做什么？" - 功能说明
4. "今天天气怎么样？" - 天气查询
5. "谢谢" - 感谢回复

## 常用命令

```bash
make help      # 查看所有可用命令
make build     # 构建项目
make run       # 运行项目
make test      # 测试API
make clean     # 清理构建文件
make fmt       # 格式化代码
make vet       # 检查代码
```

## 故障排查

### 端口被占用

如果8080端口被占用，可以修改`main.go`中的端口：

```go
log.Fatal(http.ListenAndServe(":8080", router))  // 改成其他端口如 :8081
```

### 依赖下载失败

如果在国内网络环境下依赖下载失败，可以设置代理：

```bash
go env -w GOPROXY=https://goproxy.cn,direct
```

然后重新运行：

```bash
go mod download
```

## 下一步

- 查看 `README.md` 了解详细的API文档
- 修改 `service/qa_service.go` 添加更多预置问答
- 扩展功能，如接入数据库、AI模型等

