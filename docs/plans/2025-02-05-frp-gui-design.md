# FRP Web 管理工具 - 项目设计文档

**项目名称:** frp-gui
**创建日期:** 2025-02-05
**目标用户:** 个人开发者
**部署方式:** 单一二进制文件

---

## 1. 项目概述

### 1.1 目标
开发一个 Linux 下的 frp (Fast Reverse Proxy) Web 管理工具,提供图形化界面来:
- 自动下载和安装 frps/frpc
- 动态配置 frpc 转发规则
- 实时监控连接状态
- 管理 systemd 服务

### 1.2 技术栈
- **后端:** Go 1.21+ (单一二进制文件部署)
- **前端:** Vue3 + Vite + Element Plus
- **服务管理:** systemd + D-Bus
- **配置格式:** TOML (frp v0.52.0+)
- **数据存储:** SQLite

---

## 2. 功能需求

### 2.1 核心功能

#### 功能 1: FRP 安装管理
- 从 GitHub Releases 自动下载指定版本的 frp
- 支持版本选择和升级
- 安装到 `/usr/local/bin/`
- 自动创建 systemd 服务文件

#### 功能 2: FRPC 配置管理
- 可视化配置服务器连接信息
- 动态添加/编辑/删除转发规则
- 支持多种代理类型: TCP、UDP、HTTP、HTTPS、STCP
- 实时保存到 TOML 配置文件
- 配置验证和错误提示

#### 功能 3: 服务管理
- 启动/停止/重启 frpc 服务
- 实时查看服务状态(运行中/已停止/失败)
- 查看服务日志
- 开机自启动设置

#### 功能 4: 连接监控
- 显示当前活跃的代理连接
- 实时流量统计(可选)
- 连接状态变化通知

### 2.2 用户界面
- 响应式 Web 界面
- 暗色/亮色主题支持
- 实时状态更新
- 操作日志和错误提示

---

## 3. 系统架构

### 3.1 整体架构

```
┌─────────────────────────────────────────────────────────┐
│                      用户浏览器                          │
└──────────────────────┬──────────────────────────────────┘
                       │ HTTP/WebSocket
                       ▼
┌─────────────────────────────────────────────────────────┐
│                 前端 (Vue3 SPA)                         │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌────────┐ │
│  │ 配置页面  │  │ 监控页面  │  │ 日志页面  │  │ 设置   │ │
│  └──────────┘  └──────────┘  └──────────┘  └────────┘ │
└──────────────────────────┬──────────────────────────────┘
                           │ REST API
                           ▼
┌─────────────────────────────────────────────────────────┐
│              后端 (Go Web 服务)                         │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌────────┐ │
│  │ API 路由  │  │ 权限管理  │  │ 配置管理  │  │ 日志  │ │
│  └──────────┘  └──────────┘  └──────────┘  └────────┘ │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐              │
│  │ 服务管理  │  │ FRP 管理  │  │ 状态监控  │              │
│  └──────────┘  └──────────┘  └──────────┘              │
└──────────────────────────┬──────────────────────────────┘
                           │
         ┌─────────────────┼─────────────────┐
         │                 │                 │
         ▼                 ▼                 ▼
   ┌──────────┐     ┌──────────┐     ┌──────────┐
   │ systemd  │     │ frpc.ini │     │ SQLite   │
   │ D-Bus    │     │ (TOML)   │     │ 数据库   │
   └──────────┘     └──────────┘     └──────────┘
```

### 3.2 目录结构

```
frp-gui/
├── backend/
│   ├── main.go                 # 程序入口
│   ├── api/                    # API 路由
│   │   ├── handlers.go
│   │   ├── middleware.go
│   │   └── routes.go
│   ├── services/               # 业务逻辑
│   │   ├── frp_service.go      # FRP 管理服务
│   │   ├── config_service.go   # 配置管理服务
│   │   ├── systemd_service.go  # systemd 交互
│   │   └── download_service.go # 下载管理
│   ├── models/                 # 数据模型
│   │   ├── config.go
│   │   └── proxy.go
│   ├── db/                     # 数据库
│   │   └── sqlite.go
│   ├── utils/                  # 工具函数
│   │   ├── permissions.go
│   │   └── toml.go
│   └── embed/                  # 嵌入的前端资源
│       └── dist/
├── frontend/
│   ├── src/
│   │   ├── components/         # Vue 组件
│   │   ├── views/              # 页面视图
│   │   ├── api/                # API 调用
│   │   ├── stores/             # Pinia stores
│   │   └── main.ts
│   ├── package.json
│   └── vite.config.ts
├── docs/
│   └── plans/
│       └── 2025-02-05-frp-gui-design.md
├── Makefile                    # 构建脚本
└── README.md
```

---

## 4. API 设计

### 4.1 RESTful API 端点

#### FRP 管理
```
GET    /api/frp/versions         # 获取可用版本列表
POST   /api/frp/install          # 安装指定版本
GET    /api/frp/status           # 获取当前安装状态
POST   /api/frp/upgrade          # 升级到新版本
```

#### 配置管理
```
GET    /api/config               # 获取当前配置
PUT    /api/config               # 更新服务器配置
GET    /api/config/proxies       # 获取所有代理规则
POST   /api/config/proxies       # 添加代理规则
PUT    /api/config/proxies/:id   # 更新代理规则
DELETE /api/config/proxies/:id   # 删除代理规则
POST   /api/config/validate      # 验证配置
POST   /api/config/apply         # 应用配置并重启服务
```

#### 服务管理
```
GET    /api/service/status       # 获取服务状态
POST   /api/service/start        # 启动服务
POST   /api/service/stop         # 停止服务
POST   /api/service/restart      # 重启服务
POST   /api/service/enable       # 开机自启动
POST   /api/service/disable      # 禁用开机自启动
GET    /api/service/logs         # 获取服务日志
```

#### 监控数据
```
GET    /api/monitor/connections  # 获取连接信息
GET    /api/monitor/stats        # 获取统计数据
```

### 4.2 WebSocket 端点
```
WS     /api/ws/events            # 实时事件推送(服务状态变化、日志等)
```

---

## 5. 数据模型

### 5.1 FRP 配置模型

```go
// FrpcConfig FRP 客户端配置
type FrpcConfig struct {
    ServerAddr string       `toml:"serverAddr"`
    ServerPort int          `toml:"serverPort"`
    Auth       AuthConfig   `toml:"auth"`
    Proxies    []ProxyConfig `toml:"proxies"`
}

// AuthConfig 认证配置
type AuthConfig struct {
    Token string `toml:"token"`
}

// ProxyConfig 代理配置
type ProxyConfig struct {
    Name          string `toml:"name"`
    Type          string `toml:"type"`        // tcp, udp, http, https, stcp
    LocalIP       string `toml:"localIP"`
    LocalPort     int    `toml:"localPort"`
    RemotePort    int    `toml:"remotePort,omitempty"`
    CustomDomains []string `toml:"customDomains,omitempty"`
}
```

### 5.2 应用配置模型

```go
// AppConfig 应用配置
type AppConfig struct {
    Server   ServerConfig   `yaml:"server"`
    FRP      FRPConfig      `yaml:"frp"`
    Database DatabaseConfig `yaml:"database"`
}

type ServerConfig struct {
    ListenAddr string `yaml:"listenAddr"`
    ListenPort int    `yaml:"listenPort"`
    LogLevel   string `yaml:"logLevel"`
}

type FRPConfig struct {
    ConfigPath  string `yaml:"configPath"`  // /etc/frp/frpc.toml
    BinaryPath  string `yaml:"binaryPath"`  // /usr/local/bin/frpc
    ServiceName string `yaml:"serviceName"` // frpc.service
}
```

### 5.3 数据库模型

```sql
-- 操作日志表
CREATE TABLE operation_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    action VARCHAR(50) NOT NULL,      -- install, start, stop, config_update
    status VARCHAR(20) NOT NULL,      -- success, failed
    message TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 代理规则历史表
CREATE TABLE proxy_history (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    proxy_name VARCHAR(100) NOT NULL,
    config_json TEXT NOT NULL,
    action VARCHAR(20),               -- created, updated, deleted
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

---

## 6. 核心技术实现

### 6.1 Systemd 服务管理 (D-Bus)

```go
package services

import (
    "context"
    "github.com/coreos/go-systemd/v22/dbus"
)

type SystemdService struct {
    conn *dbus.Conn
}

func NewSystemdService() (*SystemdService, error) {
    conn, err := dbus.NewSystemdConnection(context.Background())
    if err != nil {
        return nil, err
    }
    return &SystemdService{conn: conn}, nil
}

func (s *SystemdService) StartService(serviceName string) error {
    _, err := s.conn.StartUnit(serviceName+".service", "replace", nil)
    return err
}

func (s *SystemdService) StopService(serviceName string) error {
    _, err := s.conn.StopUnit(serviceName+".service", "replace", nil)
    return err
}

func (s *SystemdService) RestartService(serviceName string) error {
    _, err := s.conn.RestartUnit(serviceName+".service", "replace", nil)
    return err
}

func (s *SystemdService) GetServiceStatus(serviceName string) (string, error) {
    status, err := s.conn.GetUnitProperty(serviceName+".service", "ActiveState")
    if err != nil {
        return "", err
    }
    return status.Value.String(), nil
}
```

### 6.2 配置文件管理 (TOML)

```go
package services

import (
    "os"
    "github.com/BurntSushi/toml"
)

type ConfigService struct {
    configPath string
}

func (c *ConfigService) LoadConfig() (*FrpcConfig, error) {
    data, err := os.ReadFile(c.configPath)
    if err != nil {
        return nil, err
    }

    var config FrpcConfig
    err = toml.Unmarshal(data, &config)
    return &config, err
}

func (c *ConfigService) SaveConfig(config *FrpcConfig) error {
    // 备份原配置
    c.backupConfig()

    file, err := os.Create(c.configPath)
    if err != nil {
        return err
    }
    defer file.Close()

    return toml.NewEncoder(file).Encode(config)
}

func (c *ConfigService) AddProxy(proxy ProxyConfig) error {
    config, err := c.LoadConfig()
    if err != nil {
        return err
    }

    config.Proxies = append(config.Proxies, proxy)
    return c.SaveConfig(config)
}
```

### 6.3 FRP 下载和安装

```go
package services

import (
    "os/exec"
    "os"
    "io"
    "net/http"
)

type DownloadService struct {
    downloadDir string
    installPath string
}

func (d *DownloadService) DownloadVersion(version string) error {
    url := fmt.Sprintf("https://github.com/fatedier/frp/releases/download/%s/frp_%s_linux_amd64.tar.gz",
        version, version)

    resp, err := http.Get(url)
    if err != nil {
        return err
    }
    defer resp.Body.Close()

    outFile, err := os.Create(d.downloadDir + "/" + version + ".tar.gz")
    if err != nil {
        return err
    }
    defer outFile.Close()

    _, err = io.Copy(outFile, resp.Body)
    return err
}

func (d *DownloadService) Install(version string) error {
    // 解压
    cmd := exec.Command("tar", "-xzf", d.downloadDir+"/"+version+".tar.gz", "-C", d.downloadDir)
    err := cmd.Run()
    if err != nil {
        return err
    }

    // 复制到系统目录 (需要 sudo)
    cmd = exec.Command("sudo", "cp",
        d.downloadDir+"/frp_"+version+"_linux_amd64/frpc",
        d.installPath)
    err = cmd.Run()
    if err != nil {
        return err
    }

    // 设置可执行权限
    cmd = exec.Command("sudo", "chmod", "+x", d.installPath)
    return cmd.Run()
}
```

### 6.4 Go Embed 前端集成

```go
package main

import (
    "embed"
    "io/fs"
    "net/http"
    "github.com/gin-gonic/gin"
)

//go:embed frontend/dist/*
var staticFiles embed.FS

func setupRoutes(r *gin.Engine) {
    // 创建子文件系统
    distFS, _ := fs.Sub(staticFiles, "frontend/dist")

    // API 路由
    api := r.Group("/api")
    {
        api.GET("/config", handlers.GetConfig)
        api.POST("/config/proxies", handlers.AddProxy)
        // ... 其他 API
    }

    // 静态资源服务
    r.StaticFS("/assets", http.FS(distFS))

    // SPA fallback
    r.NoRoute(func(c *gin.Context) {
        c.FileFromFS("index.html", http.FS(distFS))
    })
}
```

---

## 7. 权限管理方案

### 7.1 Sudoers 配置 (推荐)

创建 `/etc/sudoers.d/frp-gui`:

```bash
# 允许 frp-gui 管理用户执行以下命令,无需密码
frp-gui-user ALL=(ALL) NOPASSWD: /usr/bin/systemctl start frpc.service
frp-gui-user ALL=(ALL) NOPASSWD: /usr/bin/systemctl stop frpc.service
frp-gui-user ALL=(ALL) NOPASSWD: /usr/bin/systemctl restart frpc.service
frp-gui-user ALL=(ALL) NOPASSWD: /usr/bin/systemctl status frpc.service
frp-gui-user ALL=(ALL) NOPASSWD: /usr/bin/systemctl enable frpc.service
frp-gui-user ALL=(ALL) NOPASSWD: /usr/bin/systemctl disable frpc.service
frp-gui-user ALL=(ALL) NOPASSWD: /usr/bin/systemctl daemon-reload
frp-gui-user ALL=(ALL) NOPASSWD: /bin/cp -f /tmp/frpc /usr/local/bin/frpc
frp-gui-user ALL=(ALL) NOPASSWD: /bin/chmod +x /usr/local/bin/frpc
frp-gui-user ALL=(ALL) NOPASSWD: /bin/mkdir -p /etc/frp
frp-gui-user ALL=(ALL) NOPASSWD: /bin/cp -f /tmp/frpc.toml /etc/frp/frpc.toml
```

### 7.2 安装脚本检测

程序启动时检测 sudoers 配置,如果未配置则提示用户:

```go
func CheckPermissions() error {
    cmd := exec.Command("sudo", "-n", "systemctl", "status")
    err := cmd.Run()

    if err != nil {
        return fmt.Errorf("权限未配置,请运行: sudo ./setup-permissions.sh")
    }
    return nil
}
```

---

## 8. 前端设计

### 8.1 页面结构

```
├── Dashboard (仪表盘)
│   ├── 服务状态卡片
│   ├── 连接统计
│   └── 最近操作日志
│
├── Config (配置管理)
│   ├── 服务器连接设置
│   └── 代理规则列表
│       ├── 添加规则
│       ├── 编辑规则
│       └── 删除规则
│
├── Service (服务管理)
│   ├── 启动/停止/重启
│   ├── 服务状态
│   ├── 开机自启动
│   └── 实时日志查看
│
└── Settings (设置)
    ├── FRP 版本管理
    ├── 应用配置
    └── 关于
```

### 8.2 技术组件

```typescript
// src/stores/frp.ts
import { defineStore } from 'pinia'

export const useFrpStore = defineStore('frp', {
  state: () => ({
    config: null,
    proxies: [],
    serviceStatus: 'unknown',
    logs: []
  }),

  actions: {
    async fetchConfig() {
      const res = await api.get('/api/config')
      this.config = res.data
    },

    async addProxy(proxy: ProxyConfig) {
      await api.post('/api/config/proxies', proxy)
      await this.fetchConfig()
    }
  }
})
```

---

## 9. 部署流程

### 9.1 开发环境

```bash
# 前端开发
cd frontend
npm install
npm run dev  # http://localhost:5173

# 后端开发 (Go)
cd backend
go run main.go  # http://localhost:8080
```

### 9.2 生产构建

```makefile
.PHONY: build clean

# 构建 Vue3 前端
build-frontend:
	cd frontend && npm run build

# 构建单一二进制文件
build-backend: build-frontend
	cd backend && go build -o ../build/frp-gui

# 构建 Linux 可执行文件
build-linux:
	GOOS=linux GOARCH=amd64 go build -o frp-gui

# 清理
clean:
	rm -rf frontend/dist
	rm -f frp-gui
```

### 9.3 安装和使用

```bash
# 1. 构建程序
make build-linux

# 2. 配置权限
sudo ./setup-permissions.sh

# 3. 运行程序
./frp-gui

# 4. 访问 Web 界面
# http://localhost:8080
```

---

## 10. 测试策略

### 10.1 单元测试
- Go 业务逻辑测试 (Go testing)
- API 端点测试 (httptest)
- 配置解析测试

### 10.2 集成测试
- Systemd 交互测试 (需要特权环境)
- 配置文件读写测试
- FRP 进程管理测试

### 10.3 E2E 测试
- 前端功能测试 (Playwright)
- 端到端工作流测试

---

## 11. 安全考虑

### 11.1 输入验证
- 所有用户输入必须验证
- 配置文件路径白名单
- 防止路径遍历攻击

### 11.2 权限最小化
- Web 服务以普通用户运行
- 仅在必要时通过 sudo 执行特权命令
- 限制 sudoers 命令范围

### 11.3 数据安全
- SQLite 数据库文件权限限制
- 配置文件包含敏感信息(Token)
- 考虑配置文件加密存储

---

## 12. 未来扩展

### 12.1 多实例管理
- 支持管理多个 frpc 实例
- 实例配置隔离

### 12.2 高级功能
- 流量统计图表
- 连接历史记录
- 告警通知

### 12.3 集成能力
- Docker 支持
- FRPS 服务器管理
- 配置模板和导入导出

---

## 13. 参考资料

- [FRP 官方文档](https://gofrp.org/zh-cn/)
- [go-systemd 库](https://pkg.go.dev/github.com/coreos/go-systemd/v22)
- [Go Embed 官方文档](https://pkg.go.dev/embed)
- [Vue3 官方文档](https://cn.vuejs.org/)
- [Element Plus](https://element-plus.org/zh-CN/)

---

**文档版本:** 1.0
**最后更新:** 2025-02-05
