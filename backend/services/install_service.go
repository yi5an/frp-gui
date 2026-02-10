package services

import (
	"archive/tar"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// InstallService FRP 安装服务
type InstallService struct {
	frpConfigDir string
	frpBinaryDir string
	frpcBinary   string
	frpsBinary   string
}

// GitHubRelease GitHub Release 信息
type GitHubRelease struct {
	TagName string  `json:"tag_name"`
	Name    string  `json:"name"`
	Body    string  `json:"body"`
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
		frpConfigDir: "/etc/frp",
		frpBinaryDir: "/usr/local/bin",
		frpcBinary:   "/usr/local/bin/frpc",
		frpsBinary:   "/usr/local/bin/frps",
	}
}

// GetAvailableVersions 获取可用的 FRP 版本列表
func (s *InstallService) GetAvailableVersions() ([]string, error) {
	log.Printf("Fetching FRP releases from GitHub...")
	resp, err := http.Get("https://api.github.com/repos/fatedier/frp/releases")
	if err != nil {
		log.Printf("Failed to fetch releases: %v", err)
		return nil, fmt.Errorf("failed to fetch releases: %w", err)
	}
	defer resp.Body.Close()

	log.Printf("GitHub API status: %d", resp.StatusCode)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Failed to read response: %v", err)
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	log.Printf("Response body length: %d bytes", len(body))

	var releases []GitHubRelease
	if err := json.Unmarshal(body, &releases); err != nil {
		log.Printf("Failed to parse JSON: %v", err)
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	log.Printf("Found %d releases", len(releases))

	// 提取版本号
	versions := make([]string, 0, len(releases))
	for _, release := range releases {
		if release.TagName != "" {
			versions = append(versions, release.TagName)
		}
	}

	log.Printf("Returning %d versions", len(versions))
	return versions, nil
}

// DownloadVersion 下载指定版本的 FRP
func (s *InstallService) DownloadVersion(version string, frpType string) (string, error) {
	// 确定类型
	if frpType != "frpc" && frpType != "frps" {
		return "", fmt.Errorf("invalid frp type, must be 'frpc' or 'frps'")
	}

	log.Printf("Downloading %s version %s", frpType, version)

	// 移除版本号前的 'v' 前缀用于文件名
	versionWithoutV := strings.TrimPrefix(version, "v")

	// 构建下载 URL - 下载完整包
	baseURL := fmt.Sprintf("https://github.com/fatedier/frp/releases/download/%s/frp_%s_linux_amd64.tar.gz", version, versionWithoutV)
	downloadURL := baseURL
	// 某些网络环境访问 GitHub Release 资源容易超时,允许通过代理/镜像前缀加速
	// 例如: export FRP_DOWNLOAD_PROXY=https://ghproxy.com/
	if proxy := strings.TrimSpace(os.Getenv("FRP_DOWNLOAD_PROXY")); proxy != "" {
		if !strings.HasSuffix(proxy, "/") {
			proxy += "/"
		}
		downloadURL = proxy + baseURL
	}

	log.Printf("Download URL: %s", downloadURL)

	// 使用唯一的临时文件名,避免并发安装/重复点击导致的文件冲突
	tmpFile, err := os.CreateTemp("", fmt.Sprintf("frp_%s_linux_amd64_*.tar.gz", versionWithoutV))
	if err != nil {
		return "", fmt.Errorf("failed to create temp file: %w", err)
	}
	archivePath := tmpFile.Name()
	_ = tmpFile.Close()

	// 下载文件
	if err := s.downloadFile(downloadURL, archivePath); err != nil {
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

	// 避免之前下载的同名文件(可能由不同用户创建)导致权限/覆盖问题
	_ = os.Remove(destPath)
	_ = os.Remove(destPath + ".part")

	client := &http.Client{Timeout: 5 * time.Minute}
	var lastErr error
	for attempt := 1; attempt <= 3; attempt++ {
		partPath := destPath + ".part"

		// 创建目标文件
		out, err := os.Create(partPath)
		if err != nil {
			return fmt.Errorf("failed to create file: %w", err)
		}

		req, err := http.NewRequest(http.MethodGet, url, nil)
		if err != nil {
			out.Close()
			_ = os.Remove(partPath)
			return fmt.Errorf("failed to create request: %w", err)
		}

		resp, err := client.Do(req)
		if err != nil {
			out.Close()
			_ = os.Remove(partPath)
			lastErr = err
			time.Sleep(time.Duration(attempt) * time.Second)
			continue
		}

		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			out.Close()
			_ = os.Remove(partPath)
			return fmt.Errorf("download failed with status %d", resp.StatusCode)
		}

		_, err = io.Copy(out, resp.Body)
		resp.Body.Close()
		closeErr := out.Close()
		if err != nil {
			_ = os.Remove(partPath)
			lastErr = err
			time.Sleep(time.Duration(attempt) * time.Second)
			continue
		}
		if closeErr != nil {
			_ = os.Remove(partPath)
			lastErr = closeErr
			time.Sleep(time.Duration(attempt) * time.Second)
			continue
		}

		// 原子替换
		if err := os.Rename(partPath, destPath); err != nil {
			_ = os.Remove(partPath)
			return fmt.Errorf("failed to finalize download: %w", err)
		}

		return nil
	}

	if lastErr != nil {
		return fmt.Errorf("failed to download: %w", lastErr)
	}
	return fmt.Errorf("failed to download")
}

// ExtractArchive 解压 tar.gz 文件
func (s *InstallService) ExtractArchive(archivePath string) (string, error) {
	extractDir, err := os.MkdirTemp("", "frp_extract_")
	if err != nil {
		return "", fmt.Errorf("failed to create extract dir: %w", err)
	}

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

		// 保留 tar 中的文件权限(尤其是可执行位),否则后续可能无法识别 frpc/frps
		if err := os.Chmod(targetPath, os.FileMode(header.Mode)); err != nil {
			return "", fmt.Errorf("failed to set file mode: %w", err)
		}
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

		if info.Name() == frpType {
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

	// 使用绝对路径避免依赖 PATH（服务/容器环境下 PATH 可能不包含 /usr/local/bin）
	binaryPath := s.frpcBinary
	if frpType == "frps" {
		binaryPath = s.frpsBinary
	}

	// 二进制不存在则视为未安装
	if _, err := os.Stat(binaryPath); err != nil {
		if os.IsNotExist(err) {
			return versionInfo, nil
		}
		return nil, fmt.Errorf("failed to stat binary: %w", err)
	}

	// 获取版本
	cmd := exec.Command(binaryPath, "--version")
	output, err := cmd.CombinedOutput()
	if err != nil {
		// 未安装
		if strings.Contains(err.Error(), "executable file not found") || strings.Contains(err.Error(), "no such file") {
			return versionInfo, nil
		}
		return nil, fmt.Errorf("failed to get version: %w", err)
	}

	// 解析版本输出
	// 可能的输出示例:
	// - "frpc version 0.52.3"
	// - "0.67.0"
	outputStr := strings.TrimSpace(string(output))
	parts := strings.Fields(outputStr)
	if len(parts) >= 3 {
		versionInfo.Version = strings.TrimPrefix(parts[2], "v")
	} else if len(parts) >= 1 {
		// 有些版本直接输出纯版本号
		versionInfo.Version = strings.TrimPrefix(parts[len(parts)-1], "v")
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
ExecStart=%s -c /etc/frp/%s.toml
LimitNOFILE=65536

[Install]
WantedBy=multi-user.target
`, strings.ToUpper(frpType[:1])+frpType[1:], binaryPath, frpType)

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
