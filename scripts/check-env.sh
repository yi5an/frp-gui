#!/bin/bash

#####################################
# FRP GUI 环境检测脚本
# 用于检测系统环境是否满足运行要求
#####################################

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 检测结果
ERRORS=0
WARNINGS=0

# 打印带颜色的消息
print_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[✓]${NC} $1"
}

print_error() {
    echo -e "${RED}[✗]${NC} $1"
    ((ERRORS++))
}

print_warning() {
    echo -e "${YELLOW}[!]${NC} $1"
    ((WARNINGS++))
}

print_section() {
    echo ""
    echo -e "${BLUE}==== $1 ====${NC}"
}

# 检测操作系统
check_os() {
    print_section "检测操作系统"

    if [[ -f /etc/os-release ]]; then
        . /etc/os-release
        OS=$ID
        OS_VERSION=$VERSION_ID
        print_success "操作系统: $PRETTY_NAME"

        # 检查是否为支持的系统
        if [[ "$OS" != "ubuntu" && "$OS" != "debian" && "$OS" != "centos" && "$OS" != "rhel" ]]; then
            print_warning "未测试的操作系统: $OS"
        fi
    else
        print_error "无法检测操作系统版本"
    fi

    # 检测内核版本
    KERNEL_VERSION=$(uname -r)
    print_success "内核版本: $KERNEL_VERSION"
}

# 检测系统架构
check_architecture() {
    print_section "检测系统架构"

    ARCH=$(uname -m)
    case $ARCH in
        x86_64)
            ARCH_TYPE="amd64"
            print_success "架构: x86_64 (amd64)"
            ;;
        aarch64)
            ARCH_TYPE="arm64"
            print_success "架构: aarch64 (arm64)"
            ;;
        armv7l)
            ARCH_TYPE="arm"
            print_success "架构: armv7l (arm)"
            ;;
        *)
            print_error "不支持的架构: $ARCH"
            ;;
    esac
}

# 检查权限
check_permissions() {
    print_section "检测权限"

    if [[ $EUID -eq 0 ]]; then
        print_success "当前为 root 用户"
        HAS_SUDO=true
    else
        print_info "当前用户: $USER"

        if sudo -n true 2>/dev/null; then
            print_success "拥有 sudo 权限 (无密码)"
            HAS_SUDO=true
        else
            if command -v sudo &> /dev/null; then
                print_warning "需要 sudo 权限来安装系统服务"
                HAS_SUDO=false
            else
                print_error "未找到 sudo 命令"
                HAS_SUDO=false
            fi
        fi
    fi
}

# 检查 systemd
check_systemd() {
    print_section "检测 Systemd"

    if command -v systemctl &> /dev/null; then
        print_success "systemctl 已安装"

        # 检查 systemd 是否运行
        if systemctl is-system-running &> /dev/null; then
            SYSTEMD_RUNNING=true
            print_success "systemd 正在运行"
        else
            print_warning "systemd 未运行"
            SYSTEMD_RUNNING=false
        fi
    else
        print_error "未安装 systemd"
        SYSTEMD_RUNNING=false
    fi
}

# 检查必要的命令
check_required_commands() {
    print_section "检测必要命令"

    REQUIRED_COMMANDS=("curl" "tar" "gzip")
    OPTIONAL_COMMANDS=("wget" "unzip")

    for cmd in "${REQUIRED_COMMANDS[@]}"; do
        if command -v $cmd &> /dev/null; then
            print_success "$cmd: $(command -v $cmd)"
        else
            print_error "未安装 $cmd"
        fi
    done

    for cmd in "${OPTIONAL_COMMANDS[@]}"; do
        if command -v $cmd &> /dev/null; then
            print_success "$cmd: $(command -v $cmd)"
        else
            print_warning "$cmd: 未安装 (可选)"
        fi
    done
}

# 检查 Go 环境
check_go() {
    print_section "检测 Go 环境"

    if command -v go &> /dev/null; then
        GO_VERSION=$(go version | awk '{print $3}')
        print_success "Go 已安装: $GO_VERSION"

        # 检查 Go 版本是否满足要求
        GO_MAJOR=$(echo $GO_VERSION | cut -d'.' -f1 | sed 's/go//')
        GO_MINOR=$(echo $GO_VERSION | cut -d'.' -f2)

        if [[ $GO_MAJOR -gt 1 || ($GO_MAJOR -eq 1 && $GO_MINOR -ge 19) ]]; then
            print_success "Go 版本满足要求 (>= 1.19)"
        else
            print_warning "Go 版本较低,建议升级到 1.19 或更高版本"
        fi

        # 检查 GOPATH 和 GOROOT
        if [[ -n "$GOPATH" ]]; then
            print_success "GOPATH: $GOPATH"
        else
            print_warning "GOPATH 未设置"
        fi

        if [[ -n "$GOROOT" ]]; then
            print_success "GOROOT: $GOROOT"
        fi
    else
        print_warning "Go 未安装 (仅编译需要)"
    fi
}

# 检查已安装的 FRP
check_frp_installed() {
    print_section "检测已安装的 FRP"

    FRPC_INSTALLED=false
    FRPS_INSTALLED=false

    if command -v frpc &> /dev/null; then
        FRPC_VERSION=$(frpc --version 2>&1 | awk '{print $3}')
        FRPC_PATH=$(which frpc)
        print_success "frpc 已安装: $FRPC_VERSION ($FRPC_PATH)"
        FRPC_INSTALLED=true
    else
        print_info "frpc 未安装"
    fi

    if command -v frps &> /dev/null; then
        FRPS_VERSION=$(frps --version 2>&1 | awk '{print $3}')
        FRPS_PATH=$(which frps)
        print_success "frps 已安装: $FRPS_VERSION ($FRPS_PATH)"
        FRPS_INSTALLED=true
    else
        print_info "frps 未安装"
    fi

    # 检查 systemd 服务
    if [[ "$SYSTEMD_RUNNING" == true ]]; then
        print_info "检查 systemd 服务..."

        if systemctl list-unit-files | grep -q "^frp-frpc.service"; then
            if systemctl is-active --quiet frp-frpc; then
                print_success "frpc 服务正在运行"
            else
                print_warning "frpc 服务未运行"
            fi
        fi

        if systemctl list-unit-files | grep -q "^frp-frps.service"; then
            if systemctl is-active --quiet frp-frps; then
                print_success "frps 服务正在运行"
            else
                print_warning "frps 服务未运行"
            fi
        fi
    fi
}

# 检查端口占用
check_ports() {
    print_section "检测常用端口"

    PORTS=(7000 80 443 7500)
    for port in "${PORTS[@]}"; do
        if netstat -tln 2>/dev/null | grep -q ":$port " || \
           ss -tln 2>/dev/null | grep -q ":$port "; then
            print_warning "端口 $port 已被占用"
        else
            print_success "端口 $port 可用"
        fi
    done
}

# 检查磁盘空间
check_disk_space() {
    print_section "检测磁盘空间"

    AVAILABLE=$(df -BG / | tail -1 | awk '{print $4}' | sed 's/G//')
    print_success "可用磁盘空间: ${AVAILABLE}G"

    if [[ $AVAILABLE -lt 1 ]]; then
        print_error "磁盘空间不足,至少需要 1GB"
    elif [[ $AVAILABLE -lt 5 ]]; then
        print_warning "磁盘空间较少,建议至少 5GB"
    fi
}

# 生成环境变量文件
generate_env_file() {
    print_section "生成环境配置"

    ENV_FILE=".env"
    cat > $ENV_FILE <<EOF
# FRP GUI 环境配置
# 生成时间: $(date)

OS=$OS
OS_VERSION=$OS_VERSION
ARCH=$ARCH
ARCH_TYPE=$ARCH_TYPE

SYSTEMD_RUNNING=$SYSTEMD_RUNNING
HAS_SUDO=$HAS_SUDO

FRPC_INSTALLED=$FRPC_INSTALLED
FRPS_INSTALLED=$FRPS_INSTALLED

FRPC_PATH=${FRPC_PATH:-}
FRPS_PATH=${FRPS_PATH:-}
EOF

    print_success "环境配置已保存到: $ENV_FILE"
}

# 主函数
main() {
    echo -e "${BLUE}"
    echo "╔═══════════════════════════════════╗"
    echo "║   FRP GUI 环境检测工具            ║"
    echo "║   版本: 1.0.0                     ║"
    echo "╚═══════════════════════════════════╝"
    echo -e "${NC}"

    check_os
    check_architecture
    check_permissions
    check_systemd
    check_required_commands
    check_go
    check_frp_installed
    check_ports
    check_disk_space
    generate_env_file

    # 总结
    echo ""
    echo -e "${BLUE}==== 检测总结 ====${NC}"

    if [[ $ERRORS -eq 0 ]]; then
        print_success "所有必要检查通过"
    else
        print_error "发现 $ERRORS 个错误"
    fi

    if [[ $WARNINGS -gt 0 ]]; then
        print_warning "发现 $WARNINGS 个警告"
    fi

    # 返回适当的退出码
    if [[ $ERRORS -gt 0 ]]; then
        exit 1
    else
        exit 0
    fi
}

# 运行主函数
main "$@"
