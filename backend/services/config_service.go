package services

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

// ConfigService FRP 配置管理服务
type ConfigService struct {
	configPath string
	backupPath string
}

// NewConfigService 创建配置服务
func NewConfigService(configPath string) *ConfigService {
	return &ConfigService{
		configPath: configPath,
		backupPath: configPath + ".backup",
	}
}

// FrpcConfig FRP 客户端配置结构
type FrpcConfig struct {
	CommonConfig `toml:"common,omitempty"`
	Proxies      []ProxyConfig `toml:"proxies,omitempty"`
}

// CommonConfig 通用配置
type CommonConfig struct {
	ServerAddr    string            `toml:"serverAddr" json:"serverAddr"`
	ServerPort    int               `toml:"serverPort" json:"serverPort"`
	Auth          *AuthConfig       `toml:"auth,omitempty" json:"auth,omitempty"`
	Transport     *TransportConfig  `toml:"transport,omitempty" json:"transport,omitempty"`
	WebServerAddr string            `toml:"webServerAddr,omitempty" json:"webServerAddr,omitempty"`
	User          string            `toml:"user,omitempty" json:"user,omitempty"`
	Metadatas     map[string]string `toml:"metadatas,omitempty" json:"metadatas,omitempty"`
}

// AuthConfig 认证配置
type AuthConfig struct {
	Method string `toml:"method,omitempty" json:"method,omitempty"`
	Token  string `toml:"token,omitempty" json:"token,omitempty"`
	SSHKey string `toml:"sshKey,omitempty" json:"sshKey,omitempty"`
}

// TransportConfig 传输层配置
type TransportConfig struct {
	Protocol             string `toml:"protocol,omitempty" json:"protocol,omitempty"`
	DialServerTimeout    int64  `toml:"dialServerTimeout,omitempty" json:"dialServerTimeout,omitempty"`
	DialServerKeepAlive  int64  `toml:"dialServerKeepAlive,omitempty" json:"dialServerKeepAlive,omitempty"`
	ConnectServerTimeout int64  `toml:"connectServerTimeout,omitempty" json:"connectServerTimeout,omitempty"`
}

// ProxyConfig 代理配置
type ProxyConfig struct {
	Name          string                 `toml:"name" json:"name"`
	Type          string                 `toml:"type" json:"type"`
	LocalIP       string                 `toml:"localIP,omitempty" json:"localIP,omitempty"`
	LocalPort     int                    `toml:"localPort" json:"localPort"`
	RemotePort    int                    `toml:"remotePort,omitempty" json:"remotePort,omitempty"`
	CustomDomains []string               `toml:"customDomains,omitempty" json:"customDomains,omitempty"`
	Subdomain     string                 `toml:"subdomain,omitempty" json:"subdomain,omitempty"`
	HealthCheck   *HealthCheckConfig     `toml:"healthCheck,omitempty" json:"healthCheck,omitempty"`
	Extra         map[string]interface{} `toml:"extra,omitempty" json:"extra,omitempty"`
}

// HealthCheckConfig 健康检查配置
type HealthCheckConfig struct {
	Type            string `toml:"type,omitempty" json:"type,omitempty"`
	URL             string `toml:"url,omitempty" json:"url,omitempty"`
	IntervalSeconds int    `toml:"intervalSeconds,omitempty" json:"intervalSeconds,omitempty"`
	TimeoutSeconds  int    `toml:"timeoutSeconds,omitempty" json:"timeoutSeconds,omitempty"`
	MaxFailed       int    `toml:"maxFailed,omitempty" json:"maxFailed,omitempty"`
}

// LoadConfig 加载配置文件
func (s *ConfigService) LoadConfig() (*FrpcConfig, error) {
	// 检查文件是否存在
	if _, err := os.Stat(s.configPath); os.IsNotExist(err) {
		// 返回默认配置
		return s.GetDefaultConfig(), nil
	}

	// 读取文件
	data, err := os.ReadFile(s.configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// 解析 TOML
	var config FrpcConfig
	if err := toml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return &config, nil
}

// SaveConfig 保存配置文件
func (s *ConfigService) SaveConfig(config *FrpcConfig) error {
	// 验证配置
	if err := s.ValidateConfig(config); err != nil {
		return fmt.Errorf("config validation failed: %w", err)
	}

	// 备份现有配置
	if err := s.backupConfig(); err != nil {
		return fmt.Errorf("failed to backup config: %w", err)
	}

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

// backupConfig 备份配置文件
func (s *ConfigService) backupConfig() error {
	// 检查原文件是否存在
	if _, err := os.Stat(s.configPath); os.IsNotExist(err) {
		return nil
	}

	// 读取原文件
	data, err := os.ReadFile(s.configPath)
	if err != nil {
		return err
	}

	// 写入备份
	return os.WriteFile(s.backupPath, data, 0644)
}

// RestoreBackup 恢复备份
func (s *ConfigService) RestoreBackup() error {
	if _, err := os.Stat(s.backupPath); os.IsNotExist(err) {
		return fmt.Errorf("no backup file found")
	}

	data, err := os.ReadFile(s.backupPath)
	if err != nil {
		return err
	}

	return os.WriteFile(s.configPath, data, 0644)
}

// AddProxy 添加代理
func (s *ConfigService) AddProxy(proxy ProxyConfig) error {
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

// UpdateProxy 更新代理
func (s *ConfigService) UpdateProxy(name string, newProxy ProxyConfig) error {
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

// DeleteProxy 删除代理
func (s *ConfigService) DeleteProxy(name string) error {
	config, err := s.LoadConfig()
	if err != nil {
		return err
	}

	// 查找并删除
	found := false
	newProxies := make([]ProxyConfig, 0, len(config.Proxies))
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

// GetProxies 获取所有代理
func (s *ConfigService) GetProxies() ([]ProxyConfig, error) {
	config, err := s.LoadConfig()
	if err != nil {
		return nil, err
	}
	return config.Proxies, nil
}

// ValidateConfig 验证配置
func (s *ConfigService) ValidateConfig(config *FrpcConfig) error {
	// 验证服务器地址
	if config.ServerAddr == "" {
		return fmt.Errorf("serverAddr is required")
	}

	// 验证服务器端口
	if config.ServerPort <= 0 || config.ServerPort > 65535 {
		return fmt.Errorf("serverPort must be between 1 and 65535")
	}

	// 验证代理配置
	proxyNames := make(map[string]bool)
	for i, proxy := range config.Proxies {
		// 验证代理名称
		if proxy.Name == "" {
			return fmt.Errorf("proxy #%d: name is required", i)
		}

		// 检查名称唯一性
		if proxyNames[proxy.Name] {
			return fmt.Errorf("duplicate proxy name: %s", proxy.Name)
		}
		proxyNames[proxy.Name] = true

		// 验证代理类型
		if proxy.Type == "" {
			return fmt.Errorf("proxy %s: type is required", proxy.Name)
		}

		// 验证本地端口
		if proxy.LocalPort <= 0 || proxy.LocalPort > 65535 {
			return fmt.Errorf("proxy %s: localPort must be between 1 and 65535", proxy.Name)
		}

		// 根据类型验证其他字段
		switch proxy.Type {
		case "tcp", "udp":
			if proxy.RemotePort <= 0 || proxy.RemotePort > 65535 {
				return fmt.Errorf("proxy %s: remotePort must be between 1 and 65535 for %s type", proxy.Name, proxy.Type)
			}
		case "http", "https":
			if len(proxy.CustomDomains) == 0 && proxy.Subdomain == "" {
				return fmt.Errorf("proxy %s: customDomains or subdomain is required for %s type", proxy.Name, proxy.Type)
			}
		}
	}

	return nil
}

// GetDefaultConfig 获取默认配置
func (s *ConfigService) GetDefaultConfig() *FrpcConfig {
	return &FrpcConfig{
		CommonConfig: CommonConfig{
			ServerAddr: "127.0.0.1",
			ServerPort: 7000,
			Auth: &AuthConfig{
				Method: "token",
				Token:  "",
			},
			Transport: &TransportConfig{
				Protocol: "tcp",
			},
		},
		Proxies: []ProxyConfig{},
	}
}

// UpdateCommonConfig 更新通用配置
func (s *ConfigService) UpdateCommonConfig(common CommonConfig) error {
	config, err := s.LoadConfig()
	if err != nil {
		return err
	}

	config.CommonConfig = common
	return s.SaveConfig(config)
}

// GetCommonConfig 获取通用配置
func (s *ConfigService) GetCommonConfig() (*CommonConfig, error) {
	config, err := s.LoadConfig()
	if err != nil {
		return nil, err
	}
	return &config.CommonConfig, nil
}

// NormalizeName 规范化代理名称
func NormalizeName(name string) string {
	// 移除特殊字符,只保留字母、数字、下划线和连字符
	name = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == '_' || r == '-' {
			return r
		}
		return -1
	}, name)

	// 如果为空,返回默认值
	if name == "" {
		name = "unnamed"
	}

	return name
}
