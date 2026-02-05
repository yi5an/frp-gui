# FRP Web 管理工具

一个 Linux 下的 frp Web 管理工具,提供图形化界面来配置和管理 FRP 内网穿透服务。

## 功能特性

- 🚀 **一键安装 FRP** - 自动从 GitHub 下载并安装指定版本
- ⚙️ **可视化配置** - 通过 Web 界面管理服务器连接和代理规则
- 🔄 **服务管理** - 启动、停止、重启 FRPC 服务
- 📊 **状态监控** - 实时查看服务状态和运行日志
- 📝 **操作日志** - 记录所有配置变更和服务操作
- 🔧 **开机自启** - 支持 systemd 服务管理

## 技术栈

- **后端**: Go + Gin + go-systemd
- **前端**: Vue3 + Vite + Element Plus + Pinia
- **数据库**: SQLite + GORM
- **部署**: 单一二进制文件 (Go embed)

## 快速开始

### 开发环境

```bash
# 安装依赖
go mod download
cd frontend && npm install

# 启动开发服务器
make dev
```

### 生产构建

```bash
# 构建单一二进制文件
make build

# 安装到系统
sudo make install
```

## 系统要求

- Linux 系统 (支持 systemd)
- Go 1.21+
- Node.js 18+ (仅开发环境)
- sudo 权限 (用于安装和服务管理)

## 项目结构

```
frp-gui/
├── backend/          # Go 后端
│   ├── api/         # API 路由和处理器
│   ├── db/          # 数据库层
│   ├── services/    # 业务逻辑服务
│   └── main.go      # 后端入口
├── frontend/        # Vue3 前端
│   ├── src/
│   │   ├── api/     # API 客户端
│   │   ├── components/  # 组件
│   │   ├── views/   # 页面
│   │   └── stores/  # 状态管理
│   └── vite.config.ts
├── docs/            # 文档
├── scripts/         # 安装和配置脚本
└── Makefile         # 构建脚本
```

## 许可证

MIT License

## 作者

yi5an
