package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"mime"
	"os"
	"path/filepath"
	"strings"

	"github.com/yi5an/frp-gui/api"
	"github.com/yi5an/frp-gui/db"

	"github.com/gin-gonic/gin"
)

var (
	// Version 版本信息
	Version = "dev"
	// BuildTime 构建时间
	BuildTime = "unknown"
)

//go:embed embed/dist/*
var staticFiles embed.FS

func main() {
	log.Printf("Starting FRP GUI v%s (built at %s)", Version, BuildTime)

	// 初始化数据库
	dataDir := "/var/lib/frp-gui"
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		log.Fatalf("Failed to create data directory: %v", err)
	}

	dbPath := filepath.Join(dataDir, "frp-gui.db")
	if err := db.InitDB(dbPath); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	log.Printf("Database initialized: %s", dbPath)
	defer db.CloseDB()

	// 创建 Gin 路由
	r := gin.Default()

	// 设置 API 路由
	api.SetupRoutes(r)

	// 配置静态文件服务
	distFS, err := fs.Sub(staticFiles, "embed/dist")
	if err != nil {
		// 如果前端资源不存在,只运行 API 模式
		log.Println("Frontend assets not found, running in API-only mode")
	} else {
		// 服务根目录的静态文件（logo.svg）
		r.GET("/logo.svg", func(c *gin.Context) {
			data, err := fs.ReadFile(distFS, "logo.svg")
			if err != nil {
				c.Writer.WriteHeader(404)
				return
			}
			c.Writer.Header().Set("Content-Type", "image/svg+xml")
			c.Writer.Header().Set("Content-Length", fmt.Sprintf("%d", len(data)))
			c.Writer.Write(data)
		})

		// 静态资源服务 - 使用自定义处理器正确处理 MIME 类型
		r.GET("/assets/*filepath", func(c *gin.Context) {
			filePath := c.Param("filepath")
			// 去掉前导斜杠并加上 assets 前缀
			filePath = "assets/" + strings.TrimPrefix(filePath, "/")

			data, err := fs.ReadFile(distFS, filePath)
			if err != nil {
				c.Writer.WriteHeader(404)
				return
			}

			// 根据 MIME 类型设置 Content-Type
			contentType := mime.TypeByExtension(filepath.Ext(filePath))
			if contentType == "" {
				contentType = "application/octet-stream"
			}

			c.Writer.Header().Set("Content-Type", contentType)
			c.Writer.Header().Set("Content-Length", fmt.Sprintf("%d", len(data)))
			c.Writer.WriteHeader(200)
			c.Writer.Write(data)
		})

		// SPA 路由 - 所有其他路径返回 index.html
		r.NoRoute(func(c *gin.Context) {
			data, err := fs.ReadFile(distFS, "index.html")
			if err != nil {
				c.Writer.WriteHeader(404)
				return
			}
			c.Writer.Header().Set("Content-Type", "text/html; charset=utf-8")
			c.Writer.Header().Set("Content-Length", fmt.Sprintf("%d", len(data)))
			c.Writer.WriteHeader(200)
			c.Writer.Write(data)
		})
		log.Println("Frontend assets loaded successfully")
	}

	// 启动服务器
	addr := ":8080"
	if port := strings.TrimSpace(os.Getenv("PORT")); port != "" {
		if strings.HasPrefix(port, ":") {
			addr = port
		} else {
			addr = ":" + port
		}
	}
	log.Printf("Server listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func init() {
	// 打印版本信息
	fmt.Printf("FRP GUI %s\n", Version)
	fmt.Printf("Build Time: %s\n", BuildTime)
}
