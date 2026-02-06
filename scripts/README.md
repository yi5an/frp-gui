# FRP GUI 安装脚本

本目录包含 FRP GUI 的环境检测和自动安装脚本。

## 脚本说明

### 1. check-env.sh - 环境检测脚本

检测系统环境是否满足 FRP GUI 运行要求。

**检测项目:**
- 操作系统类型和版本
- 系统架构 (amd64/arm64)
- 权限检查 (root/sudo)
- Systemd 状态
- 必要命令 (curl, tar, gzip)
- Go 环境 (可选)
- 已安装的 FRP 版本
- 常用端口占用情况
- 磁盘空间

**使用方法:**
```bash
./scripts/check-env.sh
```

**输出示例:**
```
╔═══════════════════════════════════╗
║   FRP GUI 环境检测工具            ║
║   版本: 1.0.0                     ║
╚═══════════════════════════════════╝

==== 检测操作系统 ====
[✓] 操作系统: Ubuntu 24.04.3 LTS
[✓] 内核版本: 6.14.0-37-generic

==== 检测系统架构 ====
[✓] 架构: x86_64 (amd64)

...
```

**输出文件:**
- `.env` - 环境配置文件 (包含所有检测结果)

---

### 2. install.sh - FRP 自动安装脚本

自动下载和安装 FRP 客户端和服务端。

**功能特性:**
- 自动检测系统架构
- 支持 frpc/frps/both 安装模式
- 自动生成配置文件模板
- 自动创建 systemd 服务
- 安装后验证和提示

**使用方法:**

```bash
# 安装默认版本 (v0.53.2) 的 frpc 和 frps
./scripts/install.sh

# 只安装 frpc
./scripts/install.sh --type frpc

# 只安装 frps
./scripts/install.sh --type frps

# 安装指定版本
./scripts/install.sh --version v0.52.3

# 完整参数示例
./scripts/install.sh \
  --version v0.53.0 \
  --type frpc \
  --dir /usr/local/bin \
  --config-dir /etc/frp
```

**命令行选项:**
```
-v, --version VERSION     指定 FRP 版本 (默认: v0.53.2)
-t, --type TYPE           安装类型: frpc, frps, both (默认: both)
-d, --dir DIR             安装目录 (默认: /usr/local/bin)
-c, --config-dir DIR      配置目录 (默认: /etc/frp)
-h, --help                显示帮助信息
```

**安装内容:**
1. 二进制文件: `/usr/local/bin/frpc` 和 `/usr/local/bin/frps`
2. 配置文件: `/etc/frp/frpc.toml` 和 `/etc/frp/frps.toml`
3. Systemd 服务: `frp-frpc.service` 和 `frp-frps.service`

**后续步骤:**

安装完成后,需要编辑配置文件并启动服务:

```bash
# 编辑 frpc 配置
sudo vim /etc/frp/frpc.toml

# 启用并启动 frpc
sudo systemctl enable frp-frpc
sudo systemctl start frp-frpc

# 查看状态
sudo systemctl status frp-frpc

# 查看日志
sudo journalctl -u frp-frpc -f
```

---

## 使用流程

### 首次安装

1. **运行环境检测**
   ```bash
   ./scripts/check-env.sh
   ```

2. **检查检测结果**
   - 确保所有必要项通过
   - 记录警告信息

3. **运行安装脚本**
   ```bash
   # 根据需要选择安装类型
   sudo ./scripts/install.sh --type frpc
   ```

4. **编辑配置文件**
   ```bash
   sudo vim /etc/frp/frpc.toml
   ```

5. **启动服务**
   ```bash
   sudo systemctl start frp-frpc
   ```

### 升级版本

```bash
# 停止旧服务
sudo systemctl stop frp-frpc

# 安装新版本
sudo ./scripts/install.sh --version v0.54.0

# 重新启动
sudo systemctl start frp-frpc
```

---

## 系统要求

### 最低要求
- **操作系统**: Linux (Ubuntu 18.04+, Debian 10+, CentOS 8+)
- **架构**: x86_64/amd64, aarch64/arm64, armv7l/arm
- **权限**: root 或 sudo 权限
- **工具**: curl 或 wget, tar, gzip

### 推荐配置
- **Systemd**: 运行中的 systemd
- **磁盘空间**: 至少 100MB 可用空间
- **内存**: 建议 512MB 以上

---

## 配置说明

### FRPC 客户端配置

基本配置模板 (`/etc/frp/frpc.toml`):

```toml
[common]
serverAddr = "127.0.0.1"  # FRP 服务器地址
serverPort = 7000          # FRP 服务器端口

# 认证 (如果服务器需要)
auth.token = "your_token_here"

# SSH 代理示例
[[proxies]]
name = "ssh"
type = "tcp"
localIP = "127.0.0.1"
localPort = 22
remotePort = 6000
```

### FRPS 服务端配置

基本配置模板 (`/etc/frp/frps.toml`):

```toml
[common]
bindAddr = "0.0.0.0"    # 绑定地址
bindPort = 7000         # 绑定端口

# 认证配置 (建议设置)
auth.token = "your_token_here"

# 虚拟主机端口
vhostHTTPPort = 80
vhostHTTPSPort = 443

# Dashboard
[webServer]
addr = "0.0.0.0"
port = 7500
user = "admin"
password = "admin"
```

---

## 常见问题

### 1. 权限不足
**错误**: `需要 root 权限或 sudo 权限`

**解决**: 使用 sudo 运行脚本
```bash
sudo ./scripts/install.sh
```

### 2. 下载失败
**错误**: `下载失败`

**解决**: 检查网络连接,或使用代理
```bash
export http_proxy=http://127.0.0.1:7890
export https_proxy=http://127.0.0.1:7890
./scripts/install.sh
```

### 3. 端口被占用
**错误**: 端口已被占用

**解决**: 修改配置文件中的端口,或停止占用端口的程序
```bash
# 查看端口占用
sudo netstat -tlnp | grep :7500
```

### 4. 服务启动失败
**错误**: 服务启动失败

**解决**: 查看日志定位问题
```bash
sudo journalctl -u frp-frpc -n 50
```

---

## 卸载

如需卸载 FRP,请执行以下步骤:

```bash
# 1. 停止并禁用服务
sudo systemctl stop frp-frpc frp-frps
sudo systemctl disable frp-frpc frp-frps

# 2. 删除服务文件
sudo rm /etc/systemd/system/frp-frpc.service
sudo rm /etc/systemd/system/frp-frps.service
sudo systemctl daemon-reload

# 3. 删除二进制文件
sudo rm /usr/local/bin/frpc
sudo rm /usr/local/bin/frps

# 4. 删除配置文件 (可选)
sudo rm -rf /etc/frp
```

---

## 参考资源

- [FRP 官方文档](https://gofrp.org/zh-cn/docs/)
- [FRP GitHub 仓库](https://github.com/fatedev/frp)
- [FRP 配置示例](https://gofrp.org/zh-cn/docs/examples/)

---

## 许可证

本脚本遵循 MIT 许可证。
