# Asset Management Platform

基于 OpenMetadata 设计模式的资产管理平台，支持元数据管理、标签体系、类目体系、数据血缘、全文搜索等核心能力。

## 预览

### 资产浏览

左侧类目树导航 + 右侧资产列表，支持按类型筛选和分页。

![资产浏览](docs/images/explore.png)

### 数据血缘

基于 @xyflow/react + dagre 自动布局的 DAG 可视化，支持上下游多层展开。

![数据血缘](docs/images/lineage.png)

## 技术栈

| 层级 | 技术 |
|------|------|
| 前端 | React 18 + TypeScript + Vite + Ant Design + @xyflow/react |
| 后端 | Go (Gin + GORM) |
| 数据库 | MySQL 8.0 |
| 搜索引擎 | Elasticsearch 7.17 |
| 包管理 | pnpm (前端) / Go Modules (后端) |
| 容器化 | Docker + Docker Compose |

## 项目结构

```
asset-management-platform/
├── backend/                    # Go 后端
│   ├── cmd/server/main.go      # 入口
│   └── internal/
│       ├── config/             # 配置
│       ├── model/              # GORM 模型 (6 表)
│       ├── dao/                # DAO 层 (接口 + 实现)
│       ├── service/            # 业务逻辑层
│       ├── handler/            # HTTP Handler
│       ├── router/             # 路由注册
│       ├── middleware/         # 中间件 (CORS)
│       └── es/                 # Elasticsearch 客户端
├── frontend/                   # React 前端
│   └── src/
│       ├── api/                # API 请求封装
│       ├── pages/              # 页面组件
│       │   ├── Explore/        # 资产浏览
│       │   ├── EntityDetail/   # 实体详情
│       │   ├── Search/         # 全文搜索
│       │   ├── TagManagement/  # 标签管理
│       │   ├── CategoryManagement/ # 类目管理
│       │   ├── Lineage/        # 数据血缘
│       │   └── Connector/      # Connector 管理
│       └── components/         # 通用组件
│           ├── Layout/         # 全局布局
│           ├── TreePanel/      # 树形面板
│           ├── TagSelect/      # 标签选择器
│           └── LineageGraph/   # 血缘 DAG 组件
├── deploy/
│   ├── mysql/init.sql          # 数据库 DDL (6 表)
│   └── elasticsearch/mappings/ # ES 索引映射
├── docker-compose.yml
└── Makefile
```

## 数据库设计 (6 表)

| 表名 | 说明 |
|------|------|
| `entity` | 万物皆 Entity (table / database / databaseService) |
| `category` | 树形类目 (asset / business)，支持软删除 |
| `category_usage` | 类目与资产的关联 |
| `tag` | 树形标签，支持软删除 |
| `tag_usage` | 标签与实体的关联 (label_type / state / source) |
| `entity_relationship` | 通用关系表 (UPSTREAM / OWNS / MANAGES 等) |

### 核心设计

- **FQN 体系**：全限定名 (如 `mysql_prod.db_order.t_order`)，SHA-256 哈希存索引
- **乐观锁**：version 字段 `DECIMAL(8,2)`，每次更新 +0.1，WHERE version = ? 防并发冲突
- **软删除**：`deleted_at BIGINT`，删除时修改 fqn_hash 加 `:timestamp` 后缀避免唯一索引冲突
- **级联删除**：Entity 删除联动清理 tag_usage / category_usage / entity_relationship

## 后端分层架构

```
Handler (HTTP 接口) → Service (业务逻辑) → DAO (数据访问) → Model (数据模型)
```

- **DAO 层**：接口定义 + 实现分离，支持事务 (`dao.Transaction`)
- **ES 双写**：Entity 创建/更新时同步写入 Elasticsearch
- **血缘 BFS**：从起点双向 BFS 遍历 UPSTREAM 关系，返回 nodes + edges

## API 接口

| 模块 | 方法 | 路径 | 说明 |
|------|------|------|------|
| Entity | POST | `/api/v1/entities` | 创建实体 |
| | GET | `/api/v1/entities` | 列表 (支持 type 过滤 + 分页) |
| | GET | `/api/v1/entities/:id` | 按 ID 查询 |
| | GET | `/api/v1/entities/name/*fqn` | 按 FQN 查询 |
| | PUT | `/api/v1/entities/:id` | 更新 (乐观锁) |
| | DELETE | `/api/v1/entities/:id` | 软删除 (级联) |
| Tag | POST | `/api/v1/tags` | 创建标签 |
| | GET | `/api/v1/tags` | 标签树 |
| | PUT | `/api/v1/tags/:id` | 更新标签 |
| | DELETE | `/api/v1/tags/:id` | 软删除 (级联子标签) |
| | POST | `/api/v1/tags/usage` | 给实体打标签 |
| | DELETE | `/api/v1/tags/usage` | 移除标签 |
| | GET | `/api/v1/tags/usage/:entityFqnHash` | 查实体标签 |
| Category | POST | `/api/v1/categories` | 创建类目 |
| | GET | `/api/v1/categories` | 类目树 (支持 type 过滤) |
| | PUT | `/api/v1/categories/:id` | 更新类目 |
| | DELETE | `/api/v1/categories/:id` | 删除 (级联子树) |
| | POST | `/api/v1/categories/usage` | 绑定资产 |
| | DELETE | `/api/v1/categories/usage` | 解绑资产 |
| | GET | `/api/v1/categories/:id/impact` | 删除影响预览 |
| Relationship | POST | `/api/v1/relationships` | 创建关系 |
| | DELETE | `/api/v1/relationships` | 删除关系 |
| | GET | `/api/v1/relationships` | 查询关系 |
| Lineage | GET | `/api/v1/lineage/:entityId` | 血缘图 (支持 depth) |
| Search | GET | `/api/v1/search` | 全文搜索 (q/type/tags/page/size) |
| Connector | POST | `/api/v1/connector/run` | 触发 Mock 数据导入 |

## 快速开始

### 前置要求

- Go 1.23+
- Node.js 20+
- pnpm
- Docker + Docker Compose

### 本地开发

```bash
# 1. 启动基础设施 (MySQL + Elasticsearch)
make dev-infra

# 2. 启动后端 (新终端)
make dev-backend

# 3. 启动前端 (新终端)
make dev-frontend

# 4. 导入 Mock 数据
curl -X POST http://localhost:8080/api/v1/connector/run

# 5. 打开浏览器
open http://localhost:5173
```

> 如果本地 3306 端口被占用，Docker MySQL 会映射到 3307，启动后端时需设置环境变量：
> ```bash
> DB_PORT=3307 make dev-backend
> ```

### Docker 部署

```bash
# 构建镜像
make build

# 启动全部服务
make up

# 访问
open http://localhost:3000

# 停止
make down

# 清理 (含数据卷)
make clean
```

## Mock 数据

调用 `POST /api/v1/connector/run` 会导入以下示例数据：

- **2 个数据库服务**：MySQL Production、PostgreSQL Analytics
- **4 个数据库**：db_order、db_user、db_analytics、db_report
- **8 张表**：t_order、t_order_item、t_user、t_user_profile、t_order_summary、t_user_behavior、t_daily_report、t_funnel_analysis
- **7 个标签**：Classification.Sensitive.PII / Financial、Classification.DataQuality.Verified / Unverified
- **6 个类目**：asset.database.mysql / postgresql、business.ecommerce.order / user
- **7 条血缘关系**：订单表 → 订单汇总表 → 日报表 等

## 前端页面

| 页面 | 功能 |
|------|------|
| 资产浏览 | 左侧类目树 + 右侧资产列表 + 类型筛选 + 分页 |
| 实体详情 | Schema / 标签 / 血缘 / 版本 四个 Tab |
| 全文搜索 | ES 关键词搜索 + 类型过滤 |
| 标签管理 | 标签树 CRUD + 子标签管理 |
| 类目管理 | 类目树 CRUD + 删除影响预览弹窗 |
| 数据血缘 | @xyflow/react DAG 可视化 + dagre 自动布局 |
| Connector | Mock 连接器列表 + 一键数据导入 |
