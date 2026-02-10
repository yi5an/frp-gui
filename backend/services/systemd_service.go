package services

import (
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/coreos/go-systemd/v22/dbus"
)

// SystemdService 封装 systemd D-Bus API
type SystemdService struct {
	conn   *dbus.Conn
	useCmd bool
}

func normalizeUnitName(serviceName string) string {
	name := strings.TrimSpace(serviceName)
	if name == "" {
		name = "frpc"
	}

	// 兼容旧的简写服务名
	switch name {
	case "frpc":
		name = "frp-frpc"
	case "frps":
		name = "frp-frps"
	}

	if !strings.HasSuffix(name, ".service") {
		name += ".service"
	}

	return name
}

// NewSystemdService 创建新的 SystemdService 实例
func NewSystemdService() (*SystemdService, error) {
	conn, err := dbus.NewSystemdConnection()
	if err != nil {
		// 在某些环境（容器/无权限/无 D-Bus）下无法连接 systemd D-Bus。
		// 这里回退到 systemctl 命令方式，保证基础功能可用。
		return &SystemdService{conn: nil, useCmd: true}, nil
	}
	return &SystemdService{conn: conn, useCmd: false}, nil
}

// Close 关闭 D-Bus 连接
func (s *SystemdService) Close() {
	if s.conn != nil {
		s.conn.Close()
	}
}

func (s *SystemdService) systemctl(args ...string) (string, error) {
	out, err := exec.Command("systemctl", args...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("systemctl %s failed: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}

// ServiceStatus 服务状态
type ServiceStatus struct {
	Name          string
	LoadState     string
	ActiveState   string
	SubState      string
	Description   string
	Enabled       bool
	MainPID       int32
	StartupTime   time.Time
	MemoryCurrent uint64
}

// StartService 启动服务
func (s *SystemdService) StartService(serviceName string) error {
	serviceName = normalizeUnitName(serviceName)
	if s.useCmd {
		_, err := s.systemctl("start", serviceName)
		return err
	}

	// 使用 Replace 模式替换现有任务
	_, err := s.conn.StartUnit(serviceName, "replace", nil)
	if err != nil {
		return fmt.Errorf("failed to start service %s: %w", serviceName, err)
	}

	return nil
}

// StopService 停止服务
func (s *SystemdService) StopService(serviceName string) error {
	serviceName = normalizeUnitName(serviceName)
	if s.useCmd {
		_, err := s.systemctl("stop", serviceName)
		return err
	}

	_, err := s.conn.StopUnit(serviceName, "replace", nil)
	if err != nil {
		return fmt.Errorf("failed to stop service %s: %w", serviceName, err)
	}

	return nil
}

// RestartService 重启服务
func (s *SystemdService) RestartService(serviceName string) error {
	serviceName = normalizeUnitName(serviceName)
	if s.useCmd {
		_, err := s.systemctl("restart", serviceName)
		return err
	}

	// 先尝试停止,然后启动
	_, err := s.conn.RestartUnit(serviceName, "replace", nil)
	if err != nil {
		return fmt.Errorf("failed to restart service %s: %w", serviceName, err)
	}

	return nil
}

// GetServiceStatus 获取服务状态
func (s *SystemdService) GetServiceStatus(serviceName string) (*ServiceStatus, error) {
	serviceName = normalizeUnitName(serviceName)
	if s.useCmd {
		out, err := s.systemctl(
			"show",
			serviceName,
			"--no-page",
			"--property=LoadState,ActiveState,SubState,Description,MainPID,MemoryCurrent,UnitFileState",
		)
		if err != nil {
			return nil, err
		}
		props := map[string]string{}
		for _, line := range strings.Split(out, "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			k, v, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			props[k] = v
		}

		status := &ServiceStatus{Name: serviceName}
		status.LoadState = props["LoadState"]
		status.ActiveState = props["ActiveState"]
		status.SubState = props["SubState"]
		status.Description = props["Description"]
		if pidStr := props["MainPID"]; pidStr != "" {
			var pid uint32
			_, _ = fmt.Sscanf(pidStr, "%d", &pid)
			status.MainPID = int32(pid)
		}
		if memStr := props["MemoryCurrent"]; memStr != "" {
			var mem uint64
			_, _ = fmt.Sscanf(memStr, "%d", &mem)
			status.MemoryCurrent = mem
		}
		ufs := props["UnitFileState"]
		status.Enabled = ufs == "enabled" || ufs == "enabled-runtime"
		return status, nil
	}

	// 获取属性（注意：这里需要传 unit name，而不是 object path）
	props, err := s.conn.GetUnitProperties(serviceName)
	if err != nil {
		return nil, fmt.Errorf("failed to get service properties: %w", err)
	}

	status := &ServiceStatus{
		Name: serviceName,
	}

	// 解析属性
	if loadState, ok := props["LoadState"]; ok {
		status.LoadState = loadState.(string)
	}
	if activeState, ok := props["ActiveState"]; ok {
		status.ActiveState = activeState.(string)
	}
	if subState, ok := props["SubState"]; ok {
		status.SubState = subState.(string)
	}
	if desc, ok := props["Description"]; ok {
		status.Description = desc.(string)
	}
	if mainPID, ok := props["MainPID"]; ok {
		status.MainPID = int32(mainPID.(uint32))
	}
	if memCurrent, ok := props["MemoryCurrent"]; ok {
		status.MemoryCurrent = memCurrent.(uint64)
	}

	// 检查是否启用
	status.Enabled, _ = s.IsServiceEnabled(serviceName)

	return status, nil
}

// IsServiceEnabled 检查服务是否启用开机自启
func (s *SystemdService) IsServiceEnabled(serviceName string) (bool, error) {
	serviceName = normalizeUnitName(serviceName)
	if s.useCmd {
		out, err := s.systemctl("is-enabled", serviceName)
		if err != nil {
			// is-enabled 对于不存在的 unit 会返回非 0
			return false, err
		}
		state := strings.TrimSpace(out)
		return state == "enabled" || state == "enabled-runtime", nil
	}

	props, err := s.conn.GetUnitProperties(serviceName)
	if err != nil {
		return false, err
	}

	// 检查 UnitFileState
	if unitFileState, ok := props["UnitFileState"]; ok {
		state := unitFileState.(string)
		return state == "enabled" || state == "enabled-runtime", nil
	}

	return false, nil
}

// EnableService 启用服务开机自启
func (s *SystemdService) EnableService(serviceName string) error {
	serviceName = normalizeUnitName(serviceName)
	if s.useCmd {
		_, err := s.systemctl("enable", "--now", serviceName)
		return err
	}

	// 启用服务
	_, _, err := s.conn.EnableUnitFiles([]string{serviceName}, true, true)
	if err != nil {
		return fmt.Errorf("failed to enable service %s: %w", serviceName, err)
	}

	// 重新加载 systemd
	err = s.conn.Reload()
	if err != nil {
		return fmt.Errorf("failed to reload systemd: %w", err)
	}

	return nil
}

// DisableService 禁用服务开机自启
func (s *SystemdService) DisableService(serviceName string) error {
	serviceName = normalizeUnitName(serviceName)
	if s.useCmd {
		_, err := s.systemctl("disable", "--now", serviceName)
		return err
	}

	// 获取文件路径
	files, err := s.conn.DisableUnitFiles([]string{serviceName}, true)
	if err != nil {
		return fmt.Errorf("failed to disable service %s: %w", serviceName, err)
	}

	if len(files) == 0 {
		return fmt.Errorf("no unit files were disabled for %s", serviceName)
	}

	// 重新加载 systemd
	err = s.conn.Reload()
	if err != nil {
		return fmt.Errorf("failed to reload systemd: %w", err)
	}

	return nil
}

// GetServiceLogs 获取服务日志(使用 journalctl)
func (s *SystemdService) GetServiceLogs(serviceName string, lines int) (string, error) {
	serviceName = normalizeUnitName(serviceName)

	// 使用 journalctl 通过命令行获取日志
	// 注意:这是简化实现,生产环境可以使用 systemd/journal 包
	// TODO: 实现完整的 journalctl 集成
	return fmt.Sprintf("Journal logs for %s (not yet implemented)", serviceName), nil
}

// IsServiceRunning 检查服务是否正在运行
func (s *SystemdService) IsServiceRunning(serviceName string) bool {
	status, err := s.GetServiceStatus(serviceName)
	if err != nil {
		return false
	}
	return status.ActiveState == "active"
}
