# DockPad

DockPad 是一个基于 Go + Vue3 +前后端分离方式开发的 Docker 管理 Web UI 项目。

## 项目简介

DockPad 提供了一个可视化的 Docker 管理平台，支持容器管理、镜像管理、网络管理、卷管理、Compose 项目编排等功能。
![alt text](image.png)

## 技术栈

### 后端

| 分类 | 技术 |
|------|------|
| 框架 | GoFrame v2.10.0 |
| 数据库 | SQLite (gogf/sqlite) |
| 认证 | JWT + TOTP 双因素认证 |
| Docker API | moby/moby, docker/cli, docker/compose |
| WebSocket | gorilla/websocket |
| 密码加密 | bcrypt |

### 前端

| 分类 | 技术 |
|------|------|
| 框架 | Vue 3.5 + TypeScript 5.9 |
| UI 组件库 | Element Plus 2.11 |
| 状态管理 | Pinia 3.0 |
| 路由 | Vue Router 4.6 |
| 构建工具 | Vite (rolldown-vite) |
| HTTP 客户端 | Axios |
| 终端模拟器 | @xterm/xterm |
| 编辑器 | @guolao/vue-monaco-editor |
| 图表 | ECharts |

## 项目结构

```
DockPad/
├── server/                    # Go 后端服务
│   ├── api/                   # API 路由定义
│   │   ├── auth/              # 认证相关 API
│   │   ├── compose/           # Compose 项目 API
│   │   ├── containers/        # 容器管理 API
│   │   ├── docker/           # Docker 服务 API
│   │   ├── images/           # 镜像管理 API
│   │   ├── networks/         # 网络管理 API
│   │   ├── registry/          # 镜像仓库 API
│   │   ├── service/          # 系统服务 API
│   │   ├── system/            # 系统信息 API
│   │   ├── user/              # 用户管理 API
│   │   └── volumes/           # 卷管理 API
│   ├── internal/
│   │   ├── cmd/               # 命令行入口
│   │   ├── consts/            # 常量定义
│   │   ├── controller/        # 控制器层
│   │   ├── dao/               # 数据访问层
│   │   ├── logic/             # 业务逻辑层
│   │   ├── middleware/        # 中间件
│   │   ├── model/             # 数据模型
│   │   ├── service/           # 服务层
│   │   └── packed/            # 静态资源打包
│   ├── manifest/
│   │   ├── config/            # 配置文件模板
│   │   ├── deploy/            # Kustomize 部署配置
│   │   └── docker/            # Docker 构建配置
│   └── main.go                # 程序入口
├── web/                       # Vue 前端应用
│   └── src/
│       ├── api/               # API 接口封装
│       ├── assets/            # 静态资源
│       ├── components/        # Vue 组件
│       ├── layouts/          # 布局组件
│       ├── router/            # 路由配置
│       ├── stores/            # Pinia 状态管理
│       ├── types/             # TypeScript 类型定义
│       ├── utils/             # 工具函数
│       └── views/             # 页面组件
└── docs.md                    # 项目文档
```

## 功能模块

### 1. 认证系统

- 用户注册与登录
- JWT 令牌认证
- TOTP 双因素认证 (Google Authenticator)
- 令牌刷新机制

### 2. 容器管理

- 容器列表查看
- 容器创建、启动、停止、重启、删除
- 容器日志查看
- 容器终端 (Web Shell)
- 容器内命令执行

### 3. 镜像管理

- 镜像列表查看
- 镜像拉取、推送、删除
- 镜像搜索
- 镜像标签管理

### 4. 网络管理

- 网络列表查看
- 网络创建、删除
- 网络详情查看

### 5. 卷管理

- 卷列表查看
- 卷创建、删除
- 卷详情查看

### 6. Compose 项目编排

- 项目列表查看
- 项目创建、删除
- YAML 文件管理 (创建、编辑、删除、验证)
- 项目启动、停止、重启、重新创建
- 项目日志查看
- 项目状态检查

### 7. 镜像仓库

- 仓库登录、登出
- 镜像仓库镜像配置
- 已登录仓库列表

### 8. 系统设置

- 用户管理 (管理员)
- TOTP 双因素认证设置
- 系统信息查看

## API 接口

所有 API 通过 `/api/v1` 前缀访问，主要模块：

| 模块 | 路径 | 说明 |
|------|------|------|
| 认证 | `/api/v1/auth/*` | 登录、注册、登出、令牌刷新、TOTP |
| 用户 | `/api/v1/user/*` | 用户管理 |
| 容器 | `/api/v1/containers/*` | 容器 CRUD 操作 |
| 镜像 | `/api/v1/images/*` | 镜像管理 |
| 网络 | `/api/v1/networks/*` | 网络管理 |
| 卷 | `/api/v1/volumes/*` | 卷管理 |
| Compose | `/api/v1/compose/*` | Compose 项目管理 |
| 仓库 | `/api/v1/registry/*` | 镜像仓库配置 |
| Docker | `/api/v1/docker/*` | Docker 服务控制 |
| 系统 | `/api/v1/system/*` | 系统信息 |

## 快速开始

```bash
git clone https://github.com/yourusername/DockPad.git
cd DockPad

# 构建
make build

# 初始化
./bin/DockPad-darwin-arm64-v0.0.1 migrate -u admin -p admin123

# 启动
./bin/DockPad-darwin-arm64-v0.0.1 run
```

## 配置说明
（可以通过-f指定配置文件位置）
后端配置文件: `server/manifest/config/config.yaml`

主要配置项:
- `server.address`: 服务监听地址 (默认 `:8000`)
- `database.default.link`: 数据库连接字符串


## 前端环境变量

| 变量名 | 说明 | 默认值 |
|--------|------|--------|
| `VITE_APP_BASE_API` | 后端 API 地址 | `http://localhost:8000/api/v1` |


## 界面展示
![概览](image.png)
![容器编排](image-1.png)
![项目编排](image-2.png)
![镜像管理](image-3.png)
![卷管理](image-4.png)
![网络管理](image-5.png)
