# Docker 部署指南

本文档介绍如何使用 Docker 部署 FRP Web 管理工具。

## 快速开始

### 方式 1: 使用 Docker Compose (推荐)

```bash
# 1. 克隆仓库
git clone https://github.com/yi5an/frp-gui.git
cd frp-gui

# 2. 启动容器
docker-compose -f docker/docker-compose.yml up -d

# 3. 查看日志
docker-compose -f docker/docker-compose.yml logs -f

# 4. 访问 Web 界面
# 浏览器打开: http://localhost:8080
```

### 方式 2: 使用 Docker 命令

```bash
# 1. 拉取镜像
docker pull yi5an/frp-gui:latest

# 2. 运行容器
docker run -d \
  --name frp-gui \
  --privileged \
  --network=host \
  -v frp-gui-data:/var/lib/frp-gui \
  -v frp-gui-config:/etc/frp \
  -v /etc/timezone:/etc/timezone:ro \
  -v /etc/localtime:/etc/localtime:ro \
  -e TZ=Asia/Shanghai \
  --restart unless-stopped \
  yi5an/frp-gui:latest

# 3. 查看日志
docker logs -f frp-gui

# 4. 访问 Web 界面
# 浏览器打开: http://localhost:8080
```

## 配置说明

### 环境变量

| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| `TZ` | `Asia/Shanghai` | 时区设置 |
| `FRP_VERSION` | `v0.53.2` | 预装的 FRP 版本 (构建时) |

### 数据卷

| 卷名 | 路径 | 说明 |
|------|------|------|
| `frp-gui-data` | `/var/lib/frp-gui` | SQLite 数据库 |
| `frp-gui-config` | `/etc/frp` | FRP 配置文件 |

### 网络端口

| 端口 | 说明 |
|------|------|
| 8080 | Web 管理界面 |
| 7000 | FRPS 服务器端口 |
| 80 | FRPS HTTP 虚拟主机 |
| 443 | FRPS HTTPS 虚拟主机 |
| 7500 | FRPS Dashboard |

**注意:** 容器使用 `--network=host` 模式,所有端口直接绑定到宿主机,无需额外映射。

## 使用指南

### 初次使用

1. **访问 Web 界面**
   ```
   http://localhost:8080
   ```

2. **环境检测**
   - 点击侧边栏"安装向导"
   - 运行环境检测确认系统就绪

3. **配置 FRP**

   **方式 A: 使用配置文件**
   ```bash
   # 进入容器
   docker exec -it frp-gui bash

   # 编辑配置文件
   vi /etc/frp/frpc.toml  # 客户端配置
   vi /etc/frp/frps.toml  # 服务端配置

   # 退出容器
   exit
   ```

   **方式 B: 使用 Web 界面**
   - 点击"配置管理"或"FRPS 配置"
   - 在界面中直接编辑配置

4. **启动服务**
   - 在 Web 界面的"服务管理"页面
   - 启动 frpc 或 frps 服务

### 管理命令

```bash
# 查看容器状态
docker ps | grep frp-gui

# 查看容器日志
docker logs -f frp-gui

# 重启容器
docker restart frp-gui

# 停止容器
docker stop frp-gui

# 启动容器
docker start frp-gui

# 删除容器
docker rm -f frp-gui

# 进入容器
docker exec -it frp-gui bash

# 查看资源占用
docker stats frp-gui

# 查看服务状态
docker exec frp-gui systemctl status frp-gui
docker exec frp-gui systemctl status frp-frpc
docker exec frp-gui systemctl status frp-frps
```

### 备份与恢复

```bash
# 备份配置
docker run --rm \
  -v frp-gui-config:/data \
  -v $(pwd)/backup:/backup \
  ubuntu tar czf /backup/frp-config-backup.tar.gz -C /data .

# 备份数据库
docker cp frp-gui:/var/lib/frp-gui/frp-gui.db ./backup/

# 恢复配置
docker run --rm \
  -v frp-gui-config:/data \
  -v $(pwd)/backup:/backup \
  ubuntu tar xzf /backup/frp-config-backup.tar.gz -C /data

# 恢复数据库
docker cp ./backup/frp-gui.db frp-gui:/var/lib/frp-gui/
docker restart frp-gui
```

### 升级

```bash
# 1. 停止并删除旧容器
docker stop frp-gui
docker rm frp-gui

# 2. 拉取新镜像
docker pull yi5an/frp-gui:latest

# 3. 启动新容器
docker run -d \
  --name frp-gui \
  --privileged \
  --network=host \
  -v frp-gui-data:/var/lib/frp-gui \
  -v frp-gui-config:/etc/frp \
  yi5an/frp-gui:latest
```

## 构建镜像

### 从源代码构建

```bash
# 1. 克隆仓库
git clone https://github.com/yi5an/frp-gui.git
cd frp-gui

# 2. 构建镜像
docker build -t yi5an/frp-gui:latest -f docker/Dockerfile .

# 3. (可选) 指定 FRP 版本
docker build \
  --build-arg FRP_VERSION=v0.52.3 \
  -t yi5an/frp-gui:v0.52.3 \
  -f docker/Dockerfile .
```

### 构建说明

镜像使用多阶段构建:
- **阶段 1**: 构建 Vue3 前端
- **阶段 2**: 构建 Go 后端 (CGO 启用,支持 SQLite)
- **阶段 3**: 运行时镜像 (Ubuntu + systemd + FRP)

最终镜像大小约 150-200MB。

## 故障排查

### 容器无法启动

```bash
# 查看详细日志
docker logs frp-gui

# 检查 systemd 状态
docker exec frp-gui systemctl status

# 检查 frp-gui 服务
docker exec frp-gui journalctl -u frp-gui -n 50
```

### 无法访问 Web 界面

1. **检查容器是否运行**
   ```bash
   docker ps | grep frp-gui
   ```

2. **检查服务状态**
   ```bash
   docker exec frp-gui systemctl status frp-gui
   ```

3. **检查防火墙**
   ```bash
   sudo ufw allow 8080/tcp
   ```

4. **查看服务日志**
   ```bash
   docker exec frp-gui journalctl -u frp-gui -f
   ```

### FRP 服务异常

```bash
# 查看 frpc 日志
docker exec frp-gui journalctl -u frp-frpc -n 50

# 查看 frps 日志
docker exec frp-gui journalctl -u frp-frps -n 50

# 手动测试 FRP
docker exec frp-gui frpc --version
docker exec frp-gui frps --version
```

### 性能优化

```bash
# 限制内存使用
docker run -d \
  --name frp-gui \
  --memory="512m" \
  --memory-swap="1g" \
  ...
```

## 安全建议

1. **修改默认密码**
   - 修改 FRPS Dashboard 密码
   - 设置认证令牌 (auth.token)

2. **限制容器权限** (可选)
   - 如果不需要管理 systemd,可以不使用 `--privileged`
   - 使用 `--cap-add=SYS_ADMIN` 替代

3. **网络隔离**
   - 生产环境考虑使用独立网络
   - 配置防火墙规则

4. **定期备份**
   - 定期备份配置文件和数据库
   - 使用卷快照功能

## 相关链接

- [项目主页](https://github.com/yi5an/frp-gui)
- [FRP 官方文档](https://gofrp.org/zh-cn/docs/)
- [Docker Hub](https://hub.docker.com/r/yi5an/frp-gui)

## 许可证

MIT License
