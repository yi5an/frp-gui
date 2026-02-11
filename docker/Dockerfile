# 多阶段构建 - 前端
FROM node:18-alpine AS frontend-builder

WORKDIR /frontend

# 安装依赖
COPY frontend/package*.json ./
RUN npm install

# 构建前端
COPY frontend/ ./
# 在 Docker 构建中，覆盖输出目录为 /frontend/dist
RUN npm run build -- --outDir=dist

# 多阶段构建 - 后端
FROM golang:1.24 AS backend-builder

WORKDIR /backend

# 安装构建依赖
RUN apt-get update && apt-get install -y \
    gcc \
    musl-dev \
    libsqlite3-dev \
    && rm -rf /var/lib/apt/lists/*

# 下载 Go 依赖
COPY backend/go.mod backend/go.sum ./
# 使用国内 Go proxy 加速下载
RUN GOPROXY=https://goproxy.cn,direct go mod download

# 复制源代码并构建
COPY backend/ ./
COPY --from=frontend-builder /frontend/dist ./embed/dist

# 构建 CGO 启用的二进制文件 (SQLite 需要 CGO)
RUN CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w" \
    -o frp-gui

# 运行时镜像
FROM ubuntu:22.04

# 避免交互式提示
ENV DEBIAN_FRONTEND=noninteractive

# 安装 systemd 和运行依赖
RUN apt-get update && apt-get install -y \
    systemd \
    systemd-sysv \
    curl \
    ca-certificates \
    sqlite3 \
    && rm -rf /var/lib/apt/lists/* \
    && apt-get clean

# 清理 systemd 的残留文件
RUN rm -rf /var/run/* /run/* /tmp/*

# 预装 FRP
ARG FRP_VERSION=v0.67.0
ARG FRP_FILE_VERSION=0.67.0
ENV FRP_VERSION=${FRP_VERSION}

# 复制并安装 FRP
COPY docker/frp_${FRP_FILE_VERSION}_linux_amd64.tar.gz /tmp/frp.tar.gz
RUN echo "Installing FRP ${FRP_VERSION}..." && \
    tar -xzf /tmp/frp.tar.gz -C /tmp && \
    cp /tmp/frp_${FRP_FILE_VERSION}_linux_amd64/frpc /usr/local/bin/ && \
    cp /tmp/frp_${FRP_FILE_VERSION}_linux_amd64/frps /usr/local/bin/ && \
    chmod +x /usr/local/bin/frpc /usr/local/bin/frps && \
    rm -rf /tmp/frp.tar.gz /tmp/frp_${FRP_FILE_VERSION}_linux_amd64

# 复制 frp-gui 二进制文件
COPY --from=backend-builder /backend/frp-gui /usr/local/bin/frp-gui
RUN chmod +x /usr/local/bin/frp-gui

# 创建必要的目录
RUN mkdir -p /etc/frp \
    /var/lib/frp-gui \
    /var/log/frp-gui

# 复制 systemd 服务文件
COPY docker/frp-gui.service /etc/systemd/system/
COPY docker/frp-frpc.service /etc/systemd/system/
COPY docker/frp-frps.service /etc/systemd/system/

# 复制默认配置模板
COPY docker/frpc.toml.example /etc/frp/
COPY docker/frps.toml.example /etc/frp/

# 启用 frp-gui 服务
RUN systemctl enable frp-gui.service

# 暴露 Web 管理界面端口
EXPOSE 8080

# 暴露 FRPS 常用端口
EXPOSE 7000 80 443 7500

# 数据卷
VOLUME ["/var/lib/frp-gui", "/etc/frp"]

# 使用 systemd 作为 init 进程
CMD ["/sbin/init"]
