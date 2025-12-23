.PHONY: all build run test clean help

# 默认目标
all: build

# 构建项目
build:
	@echo "正在构建项目..."
	@go build -o qarobot main.go
	@echo "构建完成！可执行文件：./qarobot"

# 运行项目
run:
	@echo "启动问答机器人服务..."
	@go run main.go

# 安装依赖
deps:
	@echo "正在下载依赖..."
	@go mod download
	@go mod tidy
	@echo "依赖安装完成！"

# 测试API
test:
	@echo "请确保服务已启动（在另一个终端运行 'make run'）"
	@echo "开始测试API..."
	@./test_api.sh

# 清理构建文件
clean:
	@echo "清理构建文件..."
	@rm -f qarobot
	@echo "清理完成！"

# 格式化代码
fmt:
	@echo "格式化代码..."
	@go fmt ./...
	@echo "格式化完成！"

# 检查代码
vet:
	@echo "检查代码..."
	@go vet ./...
	@echo "检查完成！"

# 帮助信息
help:
	@echo "QA Robot - 问答机器人"
	@echo ""
	@echo "可用命令："
	@echo "  make build   - 构建项目"
	@echo "  make run     - 运行项目"
	@echo "  make deps    - 安装依赖"
	@echo "  make test    - 测试API（需要先启动服务）"
	@echo "  make clean   - 清理构建文件"
	@echo "  make fmt     - 格式化代码"
	@echo "  make vet     - 检查代码"
	@echo "  make help    - 显示帮助信息"

