package services

import (
	"archive/tar"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// InstallService FRP 安装服务
type InstallService struct {
	frpConfigDir  string
	frpBinaryDir string
	frpcBinary   string
	frpsBinary   string
}

// GitHubRelease GitHub Release 信息
type GitHubRelease struct {
	TagName string `json:"tag_name"`
	Name    string `json:"name"`
	Body    string `json:"body"`
	Assets  []Asset `json:"assets"`
}

// Asset Release 资源
type Asset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
}

// FrpVersionInfo FRP 版本信息
type FrpVersionInfo struct {
	Version     string `json:"version"`
	FrpcPath    string `json:"frpc_path"`
	FrpsPath    string `json:"frps_path"`
	FrpcVersion string `json:"frpc_version"`
	FrpsVersion string `json:"frps_version"`
}

// NewInstallService 创建安装服务
func NewInstallService() *InstallService {
	return &InstallService{
		frpConfigDir:  "/etc/frp",
		frpBinaryDir: "/usr/local/bin",
		frpcBinary:   "/usr/local/bin/frpc",
		frpsBinary:   "/usr/local/bin/frps",
	}
}

// GetAvailableVersions 获取可用的 FRP 版本列表
func (s *InstallService) GetAvailableVersions() ([]string, error) {
	resp, err := http.Get("https://api.github.com/repos/fatedev/frp/releases")
	if err != nil {
		return nil, fmt.Errorf("failed to fetch releases: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var releases []GitHubRelease
	if err := json.Unmarshal(body, &releases); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	// 提取版本号
	versions := make([]string, 0, len(releases))
	for _, release := range releases {
		if release.TagName != "" {
			versions = append(versions, release.TagName)
		}
	}

	return versions, nil
}

// DownloadVersion 下载指定版本的 FRP
func (s *InstallService) DownloadVersion(version string, frpType string) (string, error) {
	// 确定类型
	if frpType != "frpc" && frpType != "frps" {
		return "", fmt.Errorf("invalid frp type, must be 'frpc' or 'frps'")
	}

	// 构建下载 URL
	baseURL := fmt.Sprintf("https://github.com/fatedev/frp/releases/download/%s/%s_linux_amd64.tar.gz", version, frpType)

	// 创建临时目录
	tmpDir := os.TempDir()
	archivePath := filepath.Join(tmpDir, fmt.Sprintf("%s_%s.tar.gz", frpType, version))

	// 下载文件
	if err := s.downloadFile(baseURL, archivePath); err != nil {
		return "", err
	}

	return archivePath, nil
}

// downloadFile 下载文件
func (s *InstallService) downloadFile(url, destPath string) error {
	// 创建目标目录
	if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// 创建目标文件
	out, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer out.Close()

	// 发起 HTTP 请求
	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("failed to download: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed with status %d", resp.StatusCode)
	}

	// 复制文件
	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return fmt.Errorf("failed to save file: %w", err)
	}

	return nil
}

// ExtractArchive 解压 tar.gz 文件
func (s *InstallService) ExtractArchive(archivePath string) (string, error) {
	tmpDir := os.TempDir()
	extractDir := filepath.Join(tmpDir, "frp_extract")

	// 打开 gzip 文件
	gzStream, err := os.Open(archivePath)
	if err != nil {
		return "", fmt.Errorf("failed to open archive: %w", err)
	}
	defer gzStream.Close()

	// 创建 gzip reader
	gzReader, err := gzip.NewReader(gzStream)
	if err != nil {
		return "", fmt.Errorf("failed to create gzip reader: %w", err)
	}

	// 创建 tar reader
	tarReader := tar.NewReader(gzReader)

	// 创建提取目录
	if err := os.MkdirAll(extractDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create extract dir: %w", err)
	}

	// 解压文件
	for {
		header, err := tarReader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", fmt.Errorf("failed to read tar header: %w", err)
		}

		targetPath := filepath.Join(extractDir, header.Name)

		// 创建目录
		if header.Typeflag == tar.TypeDir {
			if err := os.MkdirAll(targetPath, 0755); err != nil {
				return "", fmt.Errorf("failed to create directory: %w", err)
			}
			continue
		}

		// 创建文件
		outFile, err := os.Create(targetPath)
		if err != nil {
			return "", fmt.Errorf("failed to create file: %w", err)
		}

		if _, err := io.Copy(outFile, tarReader); err != nil {
			outFile.Close()
			return "", fmt.Errorf("failed to write file: %w", err)
		}
		outFile.Close()
	}

	return extractDir, nil
}

// InstallBinary 安装二进制文件
func (s *InstallService) InstallBinary(extractDir string, frpType string) error {
	// 查找二进制文件
	var binaryPath string
	err := filepath.Walk(extractDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		if info.Name() == frpType && (info.Mode()&0111) != 0 {
			binaryPath = path
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("failed to find binary: %w", err)
	}

	if binaryPath == "" {
		return fmt.Errorf("%s binary not found in archive", frpType)
	}

	// 复制到系统目录
	destBinary := filepath.Join(s.frpBinaryDir, frpType)

	// 备份现有文件
	if _, err := os.Stat(destBinary); err == nil {
		backupPath := destBinary + ".backup"
		if err := os.Rename(destBinary, backupPath); err != nil {
			return fmt.Errorf("failed to backup existing binary: %w", err)
		}
	}

	// 复制新文件
	if err := s.copyFile(binaryPath, destBinary); err != nil {
		return err
	}

	// 设置执行权限
	if err := os.Chmod(destBinary, 0755); err != nil {
		return fmt.Errorf("failed to set executable permission: %w", err)
	}

	// 清理临时文件
	os.RemoveAll(extractDir)
	os.Remove(filepath.Dir(extractDir) + ".tar.gz")

	return nil
}

// copyFile 复制文件
func (s *InstallService) copyFile(src, dst string) error {
	input, err := os.ReadFile(src)
	if err != nil {
		return err
	}

	return os.WriteFile(dst, input, 0755)
}

// GetInstalledVersion 获取已安装的版本
func (s *InstallService) GetInstalledVersion(frpType string) (*FrpVersionInfo, error) {
	versionInfo := &FrpVersionInfo{}

	// 获取版本
	cmd := exec.Command(frpType, "--version")
	output, err := cmd.CombinedOutput()
	if err != nil {
		// 未安装
		if strings.Contains(err.Error(), "executable file not found") {
			return versionInfo, nil
		}
		return nil, fmt.Errorf("failed to get version: %w", err)
	}

	// 解析版本输出
	// 示例: "frpc version 0.52.3"
	outputStr := string(output)
	parts := strings.Fields(outputStr)
	if len(parts) >= 3 {
		versionInfo.Version = strings.TrimPrefix(parts[2], "v")
	}

	// 设置路径
	if frpType == "frpc" {
		versionInfo.FrpcPath = s.frpcBinary
		versionInfo.FrpcVersion = versionInfo.Version
	} else {
		versionInfo.FrpsPath = s.frpsBinary
		versionInfo.FrpsVersion = versionInfo.Version
	}

	return versionInfo, nil
}

// CreateSystemdService 创建 systemd 服务文件
func (s *InstallService) CreateSystemdService(frpType string) error {
	serviceName := fmt.Sprintf("frp-%s", frpType)
	servicePath := fmt.Sprintf("/etc/systemd/system/%s.service", serviceName)

	// 获取正确的二进制路径
	binaryPath := s.frpcBinary
	if frpType == "frps" {
		binaryPath = s.frpsBinary
	}

	serviceContent := fmt.Sprintf(`[Unit]
Description=Frp %s Service
After=network.target

[Service]
Type=simple
User=nobody
Restart=on-failure
RestartSec=5s
ExecStart=%s %s -c /etc/frp/%s.toml
LimitNOFILE=65536

[Install]
WantedBy=multi-user.target
`, strings.ToUpper(frpType[:1])+frpType[1:], binaryPath, frpType, frpType)

	// 写入服务文件
	if err := os.WriteFile(servicePath, []byte(serviceContent), 0644); err != nil {
		return fmt.Errorf("failed to write service file: %w", err)
	}

	// 重新加载 systemd
	cmd := exec.Command("systemctl", "daemon-reload")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to reload systemd: %w", err)
	}

	return nil
}

// RemoveSystemdService 删除 systemd 服务文件
func (s *InstallService) RemoveSystemdService(frpType string) error {
	serviceName := fmt.Sprintf("frp-%s", frpType)
	servicePath := fmt.Sprintf("/etc/systemd/system/%s.service", serviceName)

	// 停止并禁用服务
	exec.Command("systemctl", "stop", serviceName).Run()
	exec.Command("systemctl", "disable", serviceName).Run()

	// 删除服务文件
	if err := os.Remove(servicePath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove service file: %w", err)
	}

	// 重新加载 systemd
	cmd := exec.Command("systemctl", "daemon-reload")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to reload systemd: %w", err)
	}

	return nil
}
