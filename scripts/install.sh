#!/bin/bash

#####################################
# FRP 自动安装脚本
# 用于自动下载和安装 FRP 客户端和服务端
#####################################

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 默认配置
DEFAULT_VERSION="v0.53.2"
INSTALL_TYPE="both"  # frpc, frps, both
BASE_URL="https://github.com/fatedev/frp/releases/download"
INSTALL_DIR="/usr/local/bin"
CONFIG_DIR="/etc/frp"
SERVICE_DIR="/etc/systemd/system"

# 打印函数
print_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[✓]${NC} $1"
}

print_error() {
    echo -e "${RED}[✗]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[!]${NC} $1"
}

print_header() {
    echo ""
    echo -e "${BLUE}==== $1 ====${NC}"
}

# 显示帮助信息
show_help() {
    cat << EOF
FRP 自动安装脚本

用法: $0 [选项]

选项:
    -v, --version VERSION     指定 FRP 版本 (默认: $DEFAULT_VERSION)
    -t, --type TYPE           安装类型: frpc, frps, both (默认: both)
    -d, --dir DIR             安装目录 (默认: $INSTALL_DIR)
    -c, --config-dir DIR      配置目录 (默认: $CONFIG_DIR)
    -h, --help                显示此帮助信息

示例:
    $0                                          # 安装默认版本的 frpc 和 frps
    $0 -v v0.52.3 -t frpc                      # 只安装 frpc v0.52.3
    $0 --version v0.53.0 --type frps           # 只安装 frps v0.53.0

EOF
}

# 解析命令行参数
parse_args() {
    while [[ $# -gt 0 ]]; do
        case $1 in
            -v|--version)
                VERSION="$2"
                shift 2
                ;;
            -t|--type)
                INSTALL_TYPE="$2"
                shift 2
                ;;
            -d|--dir)
                INSTALL_DIR="$2"
                shift 2
                ;;
            -c|--config-dir)
                CONFIG_DIR="$2"
                shift 2
                ;;
            -h|--help)
                show_help
                exit 0
                ;;
            *)
                print_error "未知选项: $1"
                show_help
                exit 1
                ;;
        esac
    done

    # 设置默认版本
    VERSION=${VERSION:-$DEFAULT_VERSION}

    # 验证安装类型
    if [[ "$INSTALL_TYPE" != "frpc" && "$INSTALL_TYPE" != "frps" && "$INSTALL_TYPE" != "both" ]]; then
        print_error "无效的安装类型: $INSTALL_TYPE"
        exit 1
    fi
}

# 检测系统架构
detect_architecture() {
    ARCH=$(uname -m)
    case $ARCH in
        x86_64)
            FRP_ARCH="amd64"
            ;;
        aarch64)
            FRP_ARCH="arm64"
            ;;
        armv7l)
            FRP_ARCH="arm"
            ;;
        *)
            print_error "不支持的架构: $ARCH"
            exit 1
            ;;
    esac
    print_success "检测到架构: $ARCH ($FRP_ARCH)"
}

# 检查权限
check_privileges() {
    if [[ $EUID -ne 0 ]]; then
        if ! sudo -n true 2>/dev/null; then
            print_error "需要 root 权限或 sudo 权限"
            print_info "请使用: sudo $0"
            exit 1
        fi
        SUDO="sudo"
    else
        SUDO=""
    fi
    print_success "权限检查通过"
}

# 检查必要的工具
check_dependencies() {
    print_header "检查依赖工具"

    local missing_deps=()

    for cmd in curl wget tar gzip; do
        if ! command -v $cmd &> /dev/null; then
            missing_deps+=($cmd)
        fi
    done

    if [[ ${#missing_deps[@]} -gt 0 ]]; then
        print_error "缺少必要的工具: ${missing_deps[*]}"
        print_info "请先安装缺少的工具"
        exit 1
    fi

    print_success "所有依赖工具已安装"
}

# 下载 FRP
download_frp() {
    print_header "下载 FRP $VERSION"

    # 确定下载工具
    if command -v wget &> /dev/null; then
        DOWNLOAD_CMD="wget -q --show-progress"
    else
        DOWNLOAD_CMD="curl -L -o"
    fi

    # 下载完整的 FRP 包 (包含 frpc 和 frps)
    FRP_FILE="frp_${VERSION#v}_linux_${FRP_ARCH}.tar.gz"
    FRP_URL="$BASE_URL/${VERSION}/${FRP_FILE}"

    print_info "下载地址: $FRP_URL"
    print_info "目标文件: $FRP_FILE"

    if [[ "$DOWNLOAD_CMD" == "wget"* ]]; then
        $DOWNLOAD_CMD "$FRP_URL" || {
            print_error "下载失败"
            exit 1
        }
    else
        $DOWNLOAD_CMD "$FRP_FILE" "$FRP_URL" || {
            print_error "下载失败"
            exit 1
        }
    fi

    print_success "下载完成: $FRP_FILE"
}

# 解压并安装
install_frp() {
    print_header "安装 FRP"

    # 解压
    print_info "解压文件..."
    tar xzf "$FRP_FILE" || {
        print_error "解压失败"
        exit 1
    }

    # 获取解压后的目录名
    EXTRACT_DIR=$(tar -tzf "$FRP_FILE" | head -1 | cut -f1 -d"/")

    # 安装 frpc
    if [[ "$INSTALL_TYPE" == "frpc" || "$INSTALL_TYPE" == "both" ]]; then
        print_info "安装 frpc..."

        $SUDO cp "$EXTRACT_DIR/frpc" "$INSTALL_DIR/" || {
            print_error "复制 frpc 失败"
            exit 1
        }

        $SUDO chmod +x "$INSTALL_DIR/frpc" || {
            print_error "设置 frpc 权限失败"
            exit 1
        }

        print_success "frpc 已安装到: $INSTALL_DIR/frpc"
    fi

    # 安装 frps
    if [[ "$INSTALL_TYPE" == "frps" || "$INSTALL_TYPE" == "both" ]]; then
        print_info "安装 frps..."

        $SUDO cp "$EXTRACT_DIR/frps" "$INSTALL_DIR/" || {
            print_error "复制 frps 失败"
            exit 1
        }

        $SUDO chmod +x "$INSTALL_DIR/frps" || {
            print_error "设置 frps 权限失败"
            exit 1
        }

        print_success "frps 已安装到: $INSTALL_DIR/frps"
    fi

    # 清理
    print_info "清理临时文件..."
    rm -rf "$EXTRACT_DIR" "$FRP_FILE"
    print_success "清理完成"
}

# 创建配置目录
create_config_dir() {
    print_header "创建配置目录"

    if [[ ! -d "$CONFIG_DIR" ]]; then
        $SUDO mkdir -p "$CONFIG_DIR" || {
            print_error "创建配置目录失败"
            exit 1
        }
        print_success "配置目录已创建: $CONFIG_DIR"
    else
        print_info "配置目录已存在: $CONFIG_DIR"
    fi
}

# 生成配置文件模板
generate_config() {
    print_header "生成配置文件模板"

    # frpc 配置模板
    if [[ "$INSTALL_TYPE" == "frpc" || "$INSTALL_TYPE" == "both" ]]; then
        print_info "生成 frpc 配置模板..."

        $SUDO tee "$CONFIG_DIR/frpc.toml" > /dev/null <<EOF
# FRP 客户端配置文件
# 生成时间: $(date)

[common]
serverAddr = "127.0.0.1"
serverPort = 7000

# 认证配置 (如果服务器需要)
# auth.token = "your_token_here"

# 示例代理配置
[[proxies]]
name = "ssh"
type = "tcp"
localIP = "127.0.0.1"
localPort = 22
remotePort = 6000
EOF

        print_success "frpc 配置模板: $CONFIG_DIR/frpc.toml"
    fi

    # frps 配置模板
    if [[ "$INSTALL_TYPE" == "frps" || "$INSTALL_TYPE" == "both" ]]; then
        print_info "生成 frps 配置模板..."

        $SUDO tee "$CONFIG_DIR/frps.toml" > /dev/null <<EOF
# FRP 服务端配置文件
# 生成时间: $(date)

[common]
bindAddr = "0.0.0.0"
bindPort = 7000

# 认证配置 (建议设置)
# auth.token = "your_token_here"

# 虚拟主机 HTTP 端口
vhostHTTPPort = 80
vhostHTTPSPort = 443

# Dashboard 配置
[webServer]
addr = "0.0.0.0"
port = 7500
user = "admin"
password = "admin"
EOF

        print_success "frps 配置模板: $CONFIG_DIR/frps.toml"
    fi
}

# 创建 systemd 服务
create_systemd_service() {
    print_header "创建 Systemd 服务"

    # frpc 服务
    if [[ "$INSTALL_TYPE" == "frpc" || "$INSTALL_TYPE" == "both" ]]; then
        print_info "创建 frpc 服务..."

        $SUDO tee "$SERVICE_DIR/frp-frpc.service" > /dev/null <<EOF
[Unit]
Description=Frp Client Service
After=network.target

[Service]
Type=simple
User=nobody
Restart=on-failure
RestartSec=5s
ExecStart=$INSTALL_DIR/frpc -c $CONFIG_DIR/frpc.toml
LimitNOFILE=65536

[Install]
WantedBy=multi-user.target
EOF

        $SUDO systemctl daemon-reload
        print_success "frpc 服务已创建: frp-frpc.service"
        print_info "启用服务命令: sudo systemctl enable frp-frpc"
        print_info "启动服务命令: sudo systemctl start frp-frpc"
    fi

    # frps 服务
    if [[ "$INSTALL_TYPE" == "frps" || "$INSTALL_TYPE" == "both" ]]; then
        print_info "创建 frps 服务..."

        $SUDO tee "$SERVICE_DIR/frp-frps.service" > /dev/null <<EOF
[Unit]
Description=Frp Server Service
After=network.target

[Service]
Type=simple
User=nobody
Restart=on-failure
RestartSec=5s
ExecStart=$INSTALL_DIR/frps -c $CONFIG_DIR/frps.toml
LimitNOFILE=65536

# 防止被多次启动
RestartPreventExitStatus=23

[Install]
WantedBy=multi-user.target
EOF

        $SUDO systemctl daemon-reload
        print_success "frps 服务已创建: frp-frps.service"
        print_info "启用服务命令: sudo systemctl enable frp-frps"
        print_info "启动服务命令: sudo systemctl start frp-frps"
    fi
}

# 验证安装
verify_installation() {
    print_header "验证安装"

    if [[ "$INSTALL_TYPE" == "frpc" || "$INSTALL_TYPE" == "both" ]]; then
        if command -v frpc &> /dev/null; then
            VERSION_OUTPUT=$(frpc --version)
            print_success "frpc 安装成功: $VERSION_OUTPUT"
        else
            print_error "frpc 安装失败"
            return 1
        fi
    fi

    if [[ "$INSTALL_TYPE" == "frps" || "$INSTALL_TYPE" == "both" ]]; then
        if command -v frps &> /dev/null; then
            VERSION_OUTPUT=$(frps --version)
            print_success "frps 安装成功: $VERSION_OUTPUT"
        else
            print_error "frps 安装失败"
            return 1
        fi
    fi
}

# 显示后续步骤
show_next_steps() {
    print_header "后续步骤"

    if [[ "$INSTALL_TYPE" == "frpc" || "$INSTALL_TYPE" == "both" ]]; then
        echo ""
        echo -e "${GREEN}FRPC 客户端:${NC}"
        echo "  1. 编辑配置文件: $SUDO vim $CONFIG_DIR/frpc.toml"
        echo "  2. 启用服务: $SUDO systemctl enable frp-frpc"
        echo "  3. 启动服务: $SUDO systemctl start frp-frpc"
        echo "  4. 查看状态: $SUDO systemctl status frp-frpc"
        echo "  5. 查看日志: $SUDO journalctl -u frp-frpc -f"
    fi

    if [[ "$INSTALL_TYPE" == "frps" || "$INSTALL_TYPE" == "both" ]]; then
        echo ""
        echo -e "${GREEN}FRPS 服务端:${NC}"
        echo "  1. 编辑配置文件: $SUDO vim $CONFIG_DIR/frps.toml"
        echo "  2. 启用服务: $SUDO systemctl enable frp-frps"
        echo "  3. 启动服务: $SUDO systemctl start frp-frps"
        echo "  4. 查看状态: $SUDO systemctl status frp-frps"
        echo "  5. 查看日志: $SUDO journalctl -u frp-frps -f"
        echo "  6. 访问 Dashboard: http://$(hostname -I | awk '{print $1}'):7500"
    fi

    echo ""
    print_info "更多配置信息请访问: https://gofrp.org/zh-cn/docs/"
}

# 主函数
main() {
    echo -e "${BLUE}"
    echo "╔═══════════════════════════════════╗"
    echo "║   FRP 自动安装脚本                ║"
    echo "║   版本: 1.0.0                     ║"
    echo "╚═══════════════════════════════════╝"
    echo -e "${NC}"

    # 解析参数
    parse_args "$@"

    # 显示安装信息
    print_header "安装信息"
    print_info "版本: $VERSION"
    print_info "类型: $INSTALL_TYPE"
    print_info "架构: $FRP_ARCH"
    print_info "安装目录: $INSTALL_DIR"
    print_info "配置目录: $CONFIG_DIR"

    # 确认安装
    echo ""
    read -p "是否继续安装? [y/N] " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        print_info "安装已取消"
        exit 0
    fi

    # 执行安装流程
    detect_architecture
    check_privileges
    check_dependencies
    download_frp
    install_frp
    create_config_dir
    generate_config
    create_systemd_service
    verify_installation
    show_next_steps

    # 完成
    print_header "安装完成"
    print_success "FRP $VERSION 安装成功!"
    echo ""
}

# 运行主函数
main "$@"
