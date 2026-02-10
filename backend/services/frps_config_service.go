package services

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

// FrpsConfigService FRPS 服务器端配置服务
type FrpsConfigService struct {
	configPath string
}

// NewFrpsConfigService 创建 FRPS 配置服务
func NewFrpsConfigService() *FrpsConfigService {
	return &FrpsConfigService{
		configPath: "/etc/frp/frps.toml",
	}
}

// FrpsConfig FRPS 配置结构
type FrpsConfig struct {
	Common        FrpsCommonConfig `toml:"common,omitempty"`
	BindAddr      string           `toml:"bindAddr,omitempty"`               // 绑定地址
	BindPort      int              `toml:"bindPort,omitempty"`               // 绑定端口
	VhostHTTP     int              `toml:"vhostHTTPPort,omitempty"`          // HTTP 虚拟主机端口
	VhostHTTPS    int              `toml:"vhostHTTPSPort,omitempty"`         // HTTPS 虚拟主机端口
	WebServer     FrpsWebServer    `toml:"webServer,omitempty"`              // Web 管理界面（新版本替代 dashboard*）
	DashboardAddr string           `toml:"dashboardAddr,omitempty" json:"-"` // 兼容旧字段：仅用于读取迁移
	DashboardUser string           `toml:"dashboardUser,omitempty" json:"-"` // 兼容旧字段：仅用于读取迁移
	DashboardPwd  string           `toml:"dashboardPwd,omitempty" json:"-"`  // 兼容旧字段：仅用于读取迁移
	Auth          FrpsAuthConfig   `toml:"auth,omitempty"`                   // 认证
	legacyToken   string           `toml:"auth.token"`                       // 兼容旧的错误格式(字面量 key)，仅用于读取迁移
	SubDomain     string           `toml:"subdomainHost,omitempty"`          // 子域名
	Proxies       []FrpsProxy      `toml:"proxies,omitempty"`                // 代理规则
}

// FrpsWebServer Web 管理界面配置（frps 新版配置）
type FrpsWebServer struct {
	Addr     string `toml:"addr,omitempty"`
	Port     int    `toml:"port,omitempty"`
	User     string `toml:"user,omitempty"`
	Password string `toml:"password,omitempty"`
}

// FrpsAuthConfig 认证配置
type FrpsAuthConfig struct {
	Token string `toml:"token,omitempty"`
}

// FrpsCommonConfig 通用配置
type FrpsCommonConfig struct {
	BindAddr string `toml:"bindAddr"`
	BindPort int    `toml:"bindPort"`
}

// FrpsProxy FRPS 代理规则
type FrpsProxy struct {
	Name        string   `toml:"name"`
	Type        string   `toml:"type"`
	Subdomain   string   `toml:"subdomain,omitempty"`
	Domains     []string `toml:"domains,omitempty"`
	Locations   []string `toml:"locations,omitempty"`
	HTTPUser    string   `toml:"httpUser,omitempty"`
	HTTPPwd     string   `toml:"httpPwd,omitempty"`
	HostRewrite string   `toml:"hostHeaderRewrite,omitempty"`
	Router      []string `toml:"router,omitempty"`
}

// LoadConfig 加载 FRPS 配置
func (s *FrpsConfigService) LoadConfig() (*FrpsConfig, error) {
	config := s.GetDefaultConfig()

	// 检查文件是否存在
	if _, err := os.Stat(s.configPath); os.IsNotExist(err) {
		return config, nil
	}

	// 读取配置文件
	data, err := os.ReadFile(s.configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	// 解析 TOML
	if err := toml.Unmarshal(data, config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// 兼容旧格式："auth.token" = "xxx"（错误的字面量 key）。读取后迁移到 [auth].token。
	if config.Auth.Token == "" && config.legacyToken != "" {
		config.Auth.Token = config.legacyToken
		config.legacyToken = ""
	}

	// 兼容旧 dashboard* 字段：迁移到 [webServer]
	if config.WebServer.Addr == "" && config.DashboardAddr != "" {
		config.WebServer.Addr = config.DashboardAddr
		if config.WebServer.Port == 0 {
			config.WebServer.Port = 7500
		}
		if config.WebServer.User == "" {
			config.WebServer.User = config.DashboardUser
		}
		if config.WebServer.Password == "" {
			config.WebServer.Password = config.DashboardPwd
		}
	}
	// 清空旧字段，避免保存时再次写回 dashboard*（新 frps 会报 unknown field）
	config.DashboardAddr = ""
	config.DashboardUser = ""
	config.DashboardPwd = ""

	return config, nil
}

// SaveConfig 保存 FRPS 配置
func (s *FrpsConfigService) SaveConfig(config *FrpsConfig) error {
	// 验证配置
	if err := s.ValidateConfig(config); err != nil {
		return fmt.Errorf("config validation failed: %w", err)
	}

	// 防御：绝不写回旧 dashboard* 字段（新 frps 不兼容）
	config.DashboardAddr = ""
	config.DashboardUser = ""
	config.DashboardPwd = ""

	// 备份现有配置
	s.backupConfig()

	// 确保目录存在
	dir := filepath.Dir(s.configPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// 序列化为 TOML
	data, err := toml.Marshal(config)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	// 写入文件
	if err := os.WriteFile(s.configPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// backupConfig 备份配置
func (s *FrpsConfigService) backupConfig() error {
	if _, err := os.Stat(s.configPath); os.IsNotExist(err) {
		return nil
	}

	data, err := os.ReadFile(s.configPath)
	if err != nil {
		return err
	}

	backupPath := s.configPath + ".backup"
	return os.WriteFile(backupPath, data, 0644)
}

// GetDefaultConfig 获取默认配置
func (s *FrpsConfigService) GetDefaultConfig() *FrpsConfig {
	return &FrpsConfig{
		BindAddr:   "0.0.0.0",
		BindPort:   7000,
		VhostHTTP:  80,
		VhostHTTPS: 443,
		Auth:       FrpsAuthConfig{Token: ""},
		WebServer: FrpsWebServer{
			Addr:     "0.0.0.0",
			Port:     7500,
			User:     "admin",
			Password: "admin",
		},
		Proxies: []FrpsProxy{},
	}
}

// ValidateConfig 验证配置
func (s *FrpsConfigService) ValidateConfig(config *FrpsConfig) error {
	// 验证绑定端口
	if config.BindPort <= 0 || config.BindPort > 65535 {
		return fmt.Errorf("bindPort must be between 1 and 65535")
	}

	// 验证 HTTP 端口
	if config.VhostHTTP != 0 && (config.VhostHTTP <= 0 || config.VhostHTTP > 65535) {
		return fmt.Errorf("vhostHTTPPort must be between 1 and 65535")
	}

	// 验证 HTTPS 端口
	if config.VhostHTTPS != 0 && (config.VhostHTTPS <= 0 || config.VhostHTTPS > 65535) {
		return fmt.Errorf("vhostHTTPSPort must be between 1 and 65535")
	}

	// 验证 WebServer 配置（仅做最轻量的 Addr 校验，避免误伤）
	if config.WebServer.Addr != "" {
		if config.WebServer.Addr != "0.0.0.0" && config.WebServer.Addr != "::" {
			parts := strings.Split(config.WebServer.Addr, ".")
			if len(parts) != 4 {
				return fmt.Errorf("invalid webServer.addr format")
			}
		}
	}

	return nil
}

// AddProxy 添加代理规则
func (s *FrpsConfigService) AddProxy(proxy FrpsProxy) error {
	config, err := s.LoadConfig()
	if err != nil {
		return err
	}

	// 检查名称是否已存在
	for _, p := range config.Proxies {
		if p.Name == proxy.Name {
			return fmt.Errorf("proxy with name '%s' already exists", proxy.Name)
		}
	}

	config.Proxies = append(config.Proxies, proxy)
	return s.SaveConfig(config)
}

// UpdateProxy 更新代理规则
func (s *FrpsConfigService) UpdateProxy(name string, newProxy FrpsProxy) error {
	config, err := s.LoadConfig()
	if err != nil {
		return err
	}

	// 查找并更新
	found := false
	for i, p := range config.Proxies {
		if p.Name == name {
			config.Proxies[i] = newProxy
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("proxy with name '%s' not found", name)
	}

	return s.SaveConfig(config)
}

// DeleteProxy 删除代理规则
func (s *FrpsConfigService) DeleteProxy(name string) error {
	config, err := s.LoadConfig()
	if err != nil {
		return err
	}

	// 查找并删除
	found := false
	newProxies := make([]FrpsProxy, 0, len(config.Proxies))
	for _, p := range config.Proxies {
		if p.Name != name {
			newProxies = append(newProxies, p)
		} else {
			found = true
		}
	}

	if !found {
		return fmt.Errorf("proxy with name '%s' not found", name)
	}

	config.Proxies = newProxies
	return s.SaveConfig(config)
}

// GetProxies 获取所有代理规则
func (s *FrpsConfigService) GetProxies() ([]FrpsProxy, error) {
	config, err := s.LoadConfig()
	if err != nil {
		return nil, err
	}
	return config.Proxies, nil
}

// RemoveSystemdService 移除 systemd 服务
func (s *FrpsConfigService) RemoveSystemdService() error {
	installService := NewInstallService()
	return installService.RemoveSystemdService("frps")
}

// ReloadService 重新加载服务配置
func (s *FrpsConfigService) ReloadService() error {
	// 发送 SIGHUP 信号给 frps
	cmd := exec.Command("pkill", "-HUP", "frps")
	if err := cmd.Run(); err != nil {
		// 如果 pkill 失败,尝试使用 systemctl
		cmd = exec.Command("systemctl", "reload", "frp-frps")
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to reload service: %w", err)
		}
	}
	return nil
}
