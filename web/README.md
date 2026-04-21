# opskvm-vue3

opskvm 前端实现，基于 Vue 3 + TypeScript + Element Plus 构建的运维管理平台。
![alt text](image.png)
前端项目地址：https://github.com/hqiaozhi/opskvm-vue3
后端项目地址：https://github.com/hqiaozhi/opskvm


## 项目简介

opskvm-vue3 是一款用于远程服务器管理的 Web 应用，提供以下核心功能：

- **KVM 远程控制** - 远程键盘、鼠标、视频监控，支持绝对/相对鼠标模式
- **Web Shell** - 基于 xterm.js 的网页终端
- **文件管理** - 远程服务器文件上传、下载、目录管理
- **镜像管理** - 系统镜像文件的管理和上传
- **唤醒管理** - WoL（Wake-on-LAN）远程唤醒主机
- **系统设置** - 摄像头配置、鼠标设置、系统配置、TOTP 双因素认证、用户管理

## 技术栈

| 分类 | 技术 |
|------|------|
| 框架 | Vue 3.5 + TypeScript 5.9 |
| UI 组件库 | Element Plus 2.11 |
| 状态管理 | Pinia 3.0 |
| 路由 | Vue Router 4.6 |
| 构建工具 | Vite (rolldown-vite) |
| HTTP 客户端 | Axios |
| 终端模拟器 | @xterm/xterm |
| 图表 | ECharts |
| 样式 | SCSS |

## 环境要求

- Node.js ^20.19.0 或 >=22.12.0
- npm 9+

## 快速开始

```bash
# 安装依赖
npm install

# 复制环境变量配置文件
cp .env.example .env

# 编辑 .env 文件，配置后端 API 地址
# VITE_APP_BASE_API=http://your-backend-api:8080

# 启动开发服务器
npm run dev

# 构建生产版本
npm run build

# 预览生产构建
npm run preview
```

## 开发命令

| 命令 | 说明 |
|------|------|
| `npm run dev` | 启动开发服务器 |
| `npm run build` | 构建生产版本（包含类型检查） |
| `npm run build-only` | 仅构建，不进行类型检查 |
| `npm run type-check` | 运行 TypeScript 类型检查 |
| `npm run lint` | 运行 ESLint 检查并自动修复 |
| `npm run format` | 运行 Prettier 格式化代码 |

## 项目结构

```
src/
├── api/                  # API 接口封装
│   ├── file.ts           # 文件管理接口
│   ├── kvm.ts            # KVM 控制接口
│   ├── mirrors.ts        # 镜像管理接口
│   ├── request.ts        # HTTP 请求封装
│   ├── shell.ts          # Shell 接口
│   ├── system.ts         # 系统配置接口
│   ├── totp.ts           # TOTP 双因素认证接口
│   ├── user.ts           # 用户接口
│   └── wake.ts           # WoL 唤醒接口
├── assets/               # 静态资源
│   └── styles/           # 全局样式
├── components/           # 公共组件
│   ├── common/           # 通用组件
│   └── icons/            # 图标组件
├── composables/          # 组合式 API
├── layouts/              # 布局组件
│   └── MainLayout.vue    # 主布局
├── router/               # 路由配置
├── stores/               # Pinia 状态管理
│   ├── device.ts         # 设备状态
│   ├── storage.ts        # 存储状态
│   └── user.ts           # 用户状态
├── types/                # TypeScript 类型定义
├── utils/                # 工具函数
│   ├── webSocketManager.ts # WebSocket 管理
│   └── md5.ts            # MD5 加密
└── views/                # 页面组件
    ├── Login/            # 登录注册页
    ├── Error/            # 错误页面
    └── admin/            # 管理后台
        ├── Remote/       # KVM 远程控制
        ├── files/        # 文件管理
        ├── mirrors/      # 镜像管理
        ├── settings/     # 系统设置
        ├── webshell/     # Web Shell
        └── wolawake/     # WoL 唤醒
```

## 配置说明

### 环境变量

| 变量名 | 说明 | 默认值 |
|--------|------|--------|
| `VITE_APP_BASE_API` | 后端 API 地址 | `http://localhost:8080` |

### Nginx 部署配置

如果使用 Nginx 部署，需要配置反向代理：

```nginx
server {
    listen 80;
    server_name your-domain.com;

    location / {
        root /path/to/dist;
        index index.html;
        try_files $uri $uri/ /index.html;
    }

    location /api {
        proxy_pass http://backend-server:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }

    # WebSocket 代理（如果需要）
    location /ws {
        proxy_pass http://backend-server:8080;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
    }
}
```

## 功能模块

### KVM 远程控制

- 视频流实时监控
- 键盘鼠标远程控制
- 支持绝对鼠标模式（适用于 BIOS/UEFI）
- 支持相对鼠标模式（适用于操作系统）
- HID 设备模拟

### 文件管理

- 目录浏览和导航
- 文件上传（支持断点续传）
- 文件下载
- 目录创建
- 文件操作（重命名、删除）

### Web Shell

- 基于 xterm.js 的终端模拟
- 支持复制粘贴
- 支持链接点击

### 镜像管理

- 镜像文件列表
- 镜像上传
- 镜像删除

### 系统设置

- **摄像头配置** - 远程摄像头管理
- **鼠标设置** - 鼠标模式配置
- **系统配置** - 系统参数设置
- **TOTP** - 双因素认证配置
- **用户管理** - 用户账户管理

### WoL 唤醒

- 主机列表管理
- 远程唤醒主机
- 唤醒状态监控

## 浏览器支持

- Chrome >= 90
- Firefox >= 88
- Safari >= 14
- Edge >= 90

## 许可证

[MIT](LICENSE)
