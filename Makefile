.PHONY: dev dev-infra dev-backend dev-frontend build up down clean

# ==================== 本地开发 ====================

# 启动基础设施（MySQL + Elasticsearch）
dev-infra:
	docker compose up -d mysql elasticsearch

# 启动后端（需先启动 dev-infra）
dev-backend:
	cd backend && go run cmd/server/main.go

# 启动前端（Vite dev server）
dev-frontend:
	cd frontend && pnpm dev

# 完整本地开发：先启动基础设施，然后手动分别启动后端和前端
dev:
	@echo "=== 启动基础设施 ==="
	docker compose up -d mysql elasticsearch
	@echo ""
	@echo "=== 基础设施已启动 ==="
	@echo "请在两个终端中分别运行："
	@echo "  make dev-backend   # 启动后端 (端口 8080)"
	@echo "  make dev-frontend  # 启动前端 (端口 5173)"

# ==================== Docker 部署 ====================

# 构建所有 Docker 镜像
build:
	docker compose build

# 启动所有服务
up:
	docker compose up -d

# 停止所有服务
down:
	docker compose down

# 清理（停止服务 + 删除数据卷）
clean:
	docker compose down -v
