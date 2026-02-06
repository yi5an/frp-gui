package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/yi5an/frp-gui/services"
)

// 默认配置文件路径
const defaultConfigPath = "/etc/frp/frpc.toml"

// SetupRoutes 配置所有 API 路由
func SetupRoutes(r *gin.Engine) {
	// API 路由组
	api := r.Group("/api")
	{
		// 健康检查
		api.GET("/health", handleHealth)

		// 版本信息
		api.GET("/version", handleVersion)

		// Systemd 服务管理
		service := api.Group("/service")
		{
			service.GET("/status", handleGetServiceStatus)
			service.POST("/start", handleStartService)
			service.POST("/stop", handleStopService)
			service.POST("/restart", handleRestartService)
			service.GET("/logs", handleGetServiceLogs)
			service.POST("/enable", handleEnableService)
			service.POST("/disable", handleDisableService)
		}

		// 配置管理
		config := api.Group("/config")
		{
			config.GET("", handleGetConfig)
			config.PUT("", handleUpdateConfig)
			config.GET("/proxies", handleGetProxies)
			config.POST("/proxies", handleAddProxy)
			config.PUT("/proxies/:id", handleUpdateProxy)
			config.DELETE("/proxies/:id", handleDeleteProxy)
			config.POST("/apply", handleApplyConfig)
		}

		// FRP 管理
		frp := api.Group("/frp")
		{
			frp.GET("/versions", handleGetVersions)
			frp.POST("/install", handleInstallFRP)
			frp.GET("/status", handleGetFRPStatus)
			frp.GET("/check-env", handleCheckEnv)
		}

		// FRPS 配置管理
		frps := api.Group("/frps")
		{
			frps.GET("/config", handleGetFrpsConfig)
			frps.PUT("/config", handleUpdateFrpsConfig)
			frps.GET("/proxies", handleGetFrpsProxies)
			frps.POST("/proxies", handleAddFrpsProxy)
			frps.PUT("/proxies/:id", handleUpdateFrpsProxy)
			frps.DELETE("/proxies/:id", handleDeleteFrpsProxy)
			frps.POST("/reload", handleReloadFrps)
		}
	}
}

// 处理器函数

// handleHealth 健康检查
func handleHealth(c *gin.Context) {
	c.JSON(200, gin.H{
		"status": "ok",
	})
}

// handleVersion 版本信息
func handleVersion(c *gin.Context) {
	c.JSON(200, gin.H{
		"version":     "dev",
		"build_time":  "unknown",
		"description": "FRP Web Management Tool",
	})
}

// Systemd 服务处理器

// handleGetServiceStatus 获取服务状态
func handleGetServiceStatus(c *gin.Context) {
	serviceName := c.DefaultQuery("service", "frpc")

	svc, err := services.NewSystemdService()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to connect to systemd",
		})
		return
	}
	defer svc.Close()

	status, err := svc.GetServiceStatus(serviceName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, status)
}

// handleStartService 启动服务
func handleStartService(c *gin.Context) {
	var req struct {
		ServiceName string `json:"service_name" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "service_name is required",
		})
		return
	}

	svc, err := services.NewSystemdService()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to connect to systemd",
		})
		return
	}
	defer svc.Close()

	if err := svc.StartService(req.ServiceName); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "started",
		"service": req.ServiceName,
	})
}

// handleStopService 停止服务
func handleStopService(c *gin.Context) {
	var req struct {
		ServiceName string `json:"service_name" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "service_name is required",
		})
		return
	}

	svc, err := services.NewSystemdService()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to connect to systemd",
		})
		return
	}
	defer svc.Close()

	if err := svc.StopService(req.ServiceName); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "stopped",
		"service": req.ServiceName,
	})
}

// handleRestartService 重启服务
func handleRestartService(c *gin.Context) {
	var req struct {
		ServiceName string `json:"service_name" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "service_name is required",
		})
		return
	}

	svc, err := services.NewSystemdService()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to connect to systemd",
		})
		return
	}
	defer svc.Close()

	if err := svc.RestartService(req.ServiceName); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "restarted",
		"service": req.ServiceName,
	})
}

// handleGetServiceLogs 获取服务日志
func handleGetServiceLogs(c *gin.Context) {
	serviceName := c.DefaultQuery("service", "frpc")
	lines := 100

	svc, err := services.NewSystemdService()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to connect to systemd",
		})
		return
	}
	defer svc.Close()

	logs, err := svc.GetServiceLogs(serviceName, lines)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"service": serviceName,
		"logs": logs,
	})
}

// handleEnableService 启用服务开机自启
func handleEnableService(c *gin.Context) {
	var req struct {
		ServiceName string `json:"service_name" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "service_name is required",
		})
		return
	}

	svc, err := services.NewSystemdService()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to connect to systemd",
		})
		return
	}
	defer svc.Close()

	if err := svc.EnableService(req.ServiceName); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "enabled",
		"service": req.ServiceName,
	})
}

// handleDisableService 禁用服务开机自启
func handleDisableService(c *gin.Context) {
	var req struct {
		ServiceName string `json:"service_name" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "service_name is required",
		})
		return
	}

	svc, err := services.NewSystemdService()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to connect to systemd",
		})
		return
	}
	defer svc.Close()

	if err := svc.DisableService(req.ServiceName); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "disabled",
		"service": req.ServiceName,
	})
}

// 配置管理处理器

// handleGetConfig 获取配置
func handleGetConfig(c *gin.Context) {
	configService := services.NewConfigService(defaultConfigPath)
	common, err := configService.GetCommonConfig()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, common)
}

// handleUpdateConfig 更新配置
func handleUpdateConfig(c *gin.Context) {
	var config services.CommonConfig
	if err := c.ShouldBindJSON(&config); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid config data",
		})
		return
	}

	configService := services.NewConfigService(defaultConfigPath)
	if err := configService.UpdateCommonConfig(config); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "updated",
	})
}

// handleGetProxies 获取代理列表
func handleGetProxies(c *gin.Context) {
	configService := services.NewConfigService(defaultConfigPath)
	proxies, err := configService.GetProxies()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"proxies": proxies,
		"count":   len(proxies),
	})
}

// handleAddProxy 添加代理
func handleAddProxy(c *gin.Context) {
	var proxy services.ProxyConfig
	if err := c.ShouldBindJSON(&proxy); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid proxy data",
		})
		return
	}

	// 规范化名称
	proxy.Name = services.NormalizeName(proxy.Name)

	configService := services.NewConfigService(defaultConfigPath)
	if err := configService.AddProxy(proxy); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "added",
		"proxy":   proxy.Name,
	})
}

// handleUpdateProxy 更新代理
func handleUpdateProxy(c *gin.Context) {
	name := c.Param("id")

	var proxy services.ProxyConfig
	if err := c.ShouldBindJSON(&proxy); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid proxy data",
		})
		return
	}

	configService := services.NewConfigService(defaultConfigPath)
	if err := configService.UpdateProxy(name, proxy); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "updated",
		"proxy":   name,
	})
}

// handleDeleteProxy 删除代理
func handleDeleteProxy(c *gin.Context) {
	name := c.Param("id")

	configService := services.NewConfigService(defaultConfigPath)
	if err := configService.DeleteProxy(name); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "deleted",
		"proxy":   name,
	})
}

// handleApplyConfig 应用配置并重启服务
func handleApplyConfig(c *gin.Context) {
	var req struct {
		ServiceName string `json:"service_name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		req.ServiceName = "frpc"
	}

	configService := services.NewConfigService(defaultConfigPath)
	config, err := configService.LoadConfig()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	// 验证配置
	if err := configService.ValidateConfig(config); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// 保存配置
	if err := configService.SaveConfig(config); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	// 重启服务
	svc, err := services.NewSystemdService()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to connect to systemd",
		})
		return
	}
	defer svc.Close()

	if err := svc.RestartService(req.ServiceName); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "applied",
		"service": req.ServiceName,
	})
}

// FRP 管理处理器

// handleGetVersions 获取可用的 FRP 版本
func handleGetVersions(c *gin.Context) {
	installService := services.NewInstallService()
	versions, err := installService.GetAvailableVersions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"versions": versions,
	})
}

// handleInstallFRP 安装指定版本的 FRP
func handleInstallFRP(c *gin.Context) {
	var req struct {
		Version string `json:"version" binding:"required"`
		FrpType  string `json:"frp_type"` // frpc 或 frps
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "version is required",
		})
		return
	}

	// 默认安装 frpc
	if req.FrpType == "" {
		req.FrpType = "frpc"
	}

	installService := services.NewInstallService()

	// 下载
	archivePath, err := installService.DownloadVersion(req.Version, req.FrpType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	// 解压
	extractDir, err := installService.ExtractArchive(archivePath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	// 安装
	if err := installService.InstallBinary(extractDir, req.FrpType); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	// 创建 systemd 服务
	if err := installService.CreateSystemdService(req.FrpType); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "installed",
		"version": req.Version,
		"frp_type": req.FrpType,
	})
}

// handleGetFRPStatus 获取 FRP 安装状态
func handleGetFRPStatus(c *gin.Context) {
	installService := services.NewInstallService()

	frpcInfo, err := installService.GetInstalledVersion("frpc")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	frpsInfo, err := installService.GetInstalledVersion("frps")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"frpc": frpcInfo,
		"frps": frpsInfo,
	})
}

// FRPS 配置管理处理器

// handleGetFrpsConfig 获取 FRPS 配置
func handleGetFrpsConfig(c *gin.Context) {
	frpsService := services.NewFrpsConfigService()
	config, err := frpsService.LoadConfig()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, config)
}

// handleUpdateFrpsConfig 更新 FRPS 配置
func handleUpdateFrpsConfig(c *gin.Context) {
	var config services.FrpsConfig
	if err := c.ShouldBindJSON(&config); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid config data",
		})
		return
	}

	frpsService := services.NewFrpsConfigService()
	if err := frpsService.SaveConfig(&config); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "updated",
	})
}

// handleGetFrpsProxies 获取 FRPS 代理列表
func handleGetFrpsProxies(c *gin.Context) {
	frpsService := services.NewFrpsConfigService()
	proxies, err := frpsService.GetProxies()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"proxies": proxies,
		"count":   len(proxies),
	})
}

// handleAddFrpsProxy 添加 FRPS 代理
func handleAddFrpsProxy(c *gin.Context) {
	var proxy services.FrpsProxy
	if err := c.ShouldBindJSON(&proxy); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid proxy data",
		})
		return
	}

	frpsService := services.NewFrpsConfigService()
	if err := frpsService.AddProxy(proxy); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "added",
		"proxy":  proxy.Name,
	})
}

// handleUpdateFrpsProxy 更新 FRPS 代理
func handleUpdateFrpsProxy(c *gin.Context) {
	name := c.Param("id")

	var proxy services.FrpsProxy
	if err := c.ShouldBindJSON(&proxy); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid proxy data",
		})
		return
	}

	frpsService := services.NewFrpsConfigService()
	if err := frpsService.UpdateProxy(name, proxy); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "updated",
		"proxy":  name,
	})
}

// handleDeleteFrpsProxy 删除 FRPS 代理
func handleDeleteFrpsProxy(c *gin.Context) {
	name := c.Param("id")

	frpsService := services.NewFrpsConfigService()
	if err := frpsService.DeleteProxy(name); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "deleted",
		"proxy":  name,
	})
}

// handleReloadFrps 重新加载 FRPS 服务
func handleReloadFrps(c *gin.Context) {
	frpsService := services.NewFrpsConfigService()
	if err := frpsService.ReloadService(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "reloaded",
	})
}

// handleCheckEnv 环境检测
func handleCheckEnv(c *gin.Context) {
	scriptPath := "./scripts/check-env.sh"

	output, err := services.RunShellScript(scriptPath)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"error":   err.Error(),
			"output":  string(output),
		})
		return
	}

	// 尝试解析生成的 .env 文件
	envContent, err := services.ReadFile(".env")
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"output":  string(output),
		})
		return
	}

	envData := services.ParseEnvFile(envContent)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"output":  string(output),
		"env":     envData,
	})
}
