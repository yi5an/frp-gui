.PHONY: dev build clean install run test help

# 变量定义
BINARY_NAME=frp-gui
BUILD_DIR=backend
FRONTEND_DIR=frontend
GO_FILES=$(shell find $(BUILD_DIR) -name '*.go')
VERSION?=dev
BUILD_TIME=$(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS=-ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME)"

help: ## 显示帮助信息
	@echo "可用命令:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

dev: ## 启动开发模式 (前端 + 后端)
	@echo "启动开发服务器..."
	@make -j2 dev-backend dev-frontend

dev-backend: ## 启动后端开发服务器
	@echo "启动后端服务器 :8080"
	@cd $(BUILD_DIR) && PORT=8081 go run main.go

dev-frontend: ## 启动前端开发服务器
	@echo "启动前端开发服务器 :5173"
	@cd $(FRONTEND_DIR) && npm run dev

build: ## 构建生产版本
	@echo "构建前端..."
	@cd $(FRONTEND_DIR) && npm run build
	@echo "构建后端..."
	@cd $(BUILD_DIR) && go build $(LDFLAGS) -o ../$(BINARY_NAME)
	@echo "构建完成: ./$(BINARY_NAME)"

clean: ## 清理构建产物
	@echo "清理构建产物..."
	@rm -rf $(FRONTEND_DIR)/dist
	@rm -rf $(BUILD_DIR)/embed/dist
	@rm -f $(BINARY_NAME)
	@echo "清理完成"

install: build ## 安装到系统 (/usr/local/bin)
	@echo "安装 $(BINARY_NAME) 到 /usr/local/bin..."
	@sudo cp $(BINARY_NAME) /usr/local/bin/
	@sudo chmod +x /usr/local/bin/$(BINARY_NAME)
	@echo "安装完成"

run: build ## 构建并运行
	@echo "运行 $(BINARY_NAME)..."
	@./$(BINARY_NAME)

test: ## 运行测试
	@echo "运行后端测试..."
	@cd $(BUILD_DIR) && go test -v ./...
	@echo "运行前端测试..."
	@cd $(FRONTEND_DIR) && npm run test

test-backend: ## 运行后端测试
	@cd $(BUILD_DIR) && go test -v ./...

test-frontend: ## 运行前端测试
	@cd $(FRONTEND_DIR) && npm run test

lint: ## 代码检查
	@echo "Go 代码检查..."
	@cd $(BUILD_DIR) && golangci-lint run
	@echo "前端代码检查..."
	@cd $(FRONTEND_DIR) && npm run lint

fmt: ## 格式化代码
	@echo "格式化 Go 代码..."
	@cd $(BUILD_DIR) && go fmt ./...
	@echo "格式化前端代码..."
	@cd $(FRONTEND_DIR) && npm run format

deps: ## 安装依赖
	@echo "安装 Go 依赖..."
	@cd $(BUILD_DIR) && go mod download
	@echo "安装前端依赖..."
	@cd $(FRONTEND_DIR) && npm install

docker-build: ## 构建 Docker 镜像
	@echo "构建 Docker 镜像: $(BINARY_NAME):$(VERSION)..."
	@docker build \
		-t $(BINARY_NAME):$(VERSION) \
		-t $(BINARY_NAME):latest \
		-f docker/Dockerfile .
	@echo "构建完成"

docker-run: ## 运行 Docker 容器
	@echo "启动 Docker 容器..."
	@docker run -d \
		--name $(BINARY_NAME) \
		--privileged \
		--network=host \
		-v $(BINARY_NAME)-data:/var/lib/frp-gui \
		-v $(BINARY_NAME)-config:/etc/frp \
		$(BINARY_NAME):latest
	@echo "容器已启动,访问: http://localhost:8080"

docker-stop: ## 停止 Docker 容器
	@docker stop $(BINARY_NAME) || true

docker-rm: ## 删除 Docker 容器
	@docker rm -f $(BINARY_NAME) || true

docker-restart: ## 重启 Docker 容器
	@docker restart $(BINARY_NAME)

docker-logs: ## 查看 Docker 容器日志
	@docker logs -f $(BINARY_NAME)

docker-exec: ## 进入 Docker 容器
	@docker exec -it $(BINARY_NAME) bash

docker-ps: ## 查看 Docker 容器状态
	@docker ps | grep $(BINARY_NAME) || echo "容器未运行"

docker-compose-up: ## 使用 docker-compose 启动
	@cd docker && docker-compose up -d

docker-compose-down: ## 使用 docker-compose 停止
	@cd docker && docker-compose down

docker-compose-logs: ## 查看 docker-compose 日志
	@cd docker && docker-compose logs -f

docker-clean: ## 清理 Docker 容器和镜像
	@echo "清理 Docker 容器..."
	@docker stop $(BINARY_NAME) 2>/dev/null || true
	@docker rm $(BINARY_NAME) 2>/dev/null || true
	@echo "清理 Docker 镜像..."
	@docker rmi $(BINARY_NAME):$(VERSION) 2>/dev/null || true
	@echo "清理完成"
