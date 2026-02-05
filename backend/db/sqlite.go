package db

import (
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB 全局数据库实例
var DB *gorm.DB

// InitDB 初始化数据库连接
func InitDB(dataPath string) error {
	var err error

	// 配置 GORM
	config := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	}

	// 打开数据库连接
	DB, err = gorm.Open(sqlite.Open(dataPath), config)
	if err != nil {
		return err
	}

	// 自动迁移表结构
	err = DB.AutoMigrate(&OperationLog{}, &ProxyHistory{})
	if err != nil {
		return err
	}

	return nil
}

// CloseDB 关闭数据库连接
func CloseDB() error {
	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// OperationLog 操作日志
type OperationLog struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// 操作类型: start, stop, restart, enable, disable, config_update, proxy_add, proxy_delete
	Action   string `gorm:"index;size:50" json:"action"`
	Target   string `gorm:"size:100" json:"target"`   // 操作目标: frpc, proxy_name
	User     string `gorm:"size:50" json:"user"`      // 操作用户
	Success  bool   `gorm:"index" json:"success"`     // 是否成功
	Message  string `gorm:"type:text" json:"message"` // 操作消息或错误信息
	Metadata string `gorm:"type:text" json:"metadata"` // JSON 格式的额外信息
}

// ProxyHistory 代理配置变更历史
type ProxyHistory struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	ProxyName string `gorm:"index;size:100" json:"proxy_name"`
	ProxyType string `gorm:"size:20" json:"proxy_type"`
	Action    string `gorm:"size:20" json:"action"` // created, updated, deleted
	Config    string `gorm:"type:text" json:"config"` // JSON 格式的代理配置
	User      string `gorm:"size:50" json:"user"`
}

// OperationLogService 操作日志服务
type OperationLogService struct{}

// NewOperationLogService 创建操作日志服务
func NewOperationLogService() *OperationLogService {
	return &OperationLogService{}
}

// Log 记录操作日志
func (s *OperationLogService) Log(action, target, user string, success bool, message string) error {
	log := &OperationLog{
		Action:  action,
		Target:  target,
		User:    user,
		Success: success,
		Message: message,
	}

	return DB.Create(log).Error
}

// GetLogs 获取操作日志列表
func (s *OperationLogService) GetLogs(offset, limit int) ([]OperationLog, int64, error) {
	var logs []OperationLog
	var total int64

	// 统计总数
	if err := DB.Model(&OperationLog{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 查询数据
	err := DB.Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&logs).Error

	return logs, total, err
}

// GetLogsByAction 根据操作类型获取日志
func (s *OperationLogService) GetLogsByAction(action string, offset, limit int) ([]OperationLog, int64, error) {
	var logs []OperationLog
	var total int64

	// 统计总数
	if err := DB.Model(&OperationLog{}).
		Where("action = ?", action).
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 查询数据
	err := DB.Where("action = ?", action).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&logs).Error

	return logs, total, err
}

// GetLogsByTarget 根据目标获取日志
func (s *OperationLogService) GetLogsByTarget(target string, offset, limit int) ([]OperationLog, int64, error) {
	var logs []OperationLog
	var total int64

	// 统计总数
	if err := DB.Model(&OperationLog{}).
		Where("target = ?", target).
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 查询数据
	err := DB.Where("target = ?", target).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&logs).Error

	return logs, total, err
}

// GetRecentLogs 获取最近的日志
func (s *OperationLogService) GetRecentLogs(limit int) ([]OperationLog, error) {
	var logs []OperationLog
	err := DB.Order("created_at DESC").
		Limit(limit).
		Find(&logs).Error
	return logs, err
}

// DeleteOldLogs 删除旧日志
func (s *OperationLogService) DeleteOldLogs(days int) error {
	cutoff := time.Now().AddDate(0, 0, -days)
	return DB.Where("created_at < ?", cutoff).Delete(&OperationLog{}).Error
}

// ProxyHistoryService 代理历史服务
type ProxyHistoryService struct{}

// NewProxyHistoryService 创建代理历史服务
func NewProxyHistoryService() *ProxyHistoryService {
	return &ProxyHistoryService{}
}

// Record 记录代理配置变更
func (s *ProxyHistoryService) Record(proxyName, proxyType, action, config, user string) error {
	history := &ProxyHistory{
		ProxyName: proxyName,
		ProxyType: proxyType,
		Action:    action,
		Config:    config,
		User:      user,
	}

	return DB.Create(history).Error
}

// GetHistory 获取代理配置历史
func (s *ProxyHistoryService) GetHistory(proxyName string, offset, limit int) ([]ProxyHistory, int64, error) {
	var histories []ProxyHistory
	var total int64

	query := DB.Model(&ProxyHistory{})
	if proxyName != "" {
		query = query.Where("proxy_name = ?", proxyName)
	}

	// 统计总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 查询数据
	query = query.Order("created_at DESC").
		Limit(limit).
		Offset(offset)

	if proxyName != "" {
		query = query.Where("proxy_name = ?", proxyName)
	}

	err := query.Find(&histories).Error
	return histories, total, err
}

// GetRecentHistory 获取最近的历史记录
func (s *ProxyHistoryService) GetRecentHistory(limit int) ([]ProxyHistory, error) {
	var histories []ProxyHistory
	err := DB.Order("created_at DESC").
		Limit(limit).
		Find(&histories).Error
	return histories, err
}

// DeleteOldHistory 删除旧历史记录
func (s *ProxyHistoryService) DeleteOldHistory(days int) error {
	cutoff := time.Now().AddDate(0, 0, -days)
	return DB.Where("created_at < ?", cutoff).Delete(&ProxyHistory{}).Error
}

// GetStats 获取统计信息
func (s *ProxyHistoryService) GetStats() (map[string]int64, error) {
	stats := make(map[string]int64)

	// 使用原生SQL查询统计不同代理名称的数量
	var totalProxies int64
	result := DB.Raw("SELECT COUNT(DISTINCT proxy_name) FROM proxy_histories").Scan(&totalProxies)
	if result.Error == nil {
		stats["total_proxies"] = totalProxies
	}

	// 今日创建的代理数量
	today := time.Now().Truncate(24 * time.Hour)
	var todayCreated int64
	if err := DB.Model(&ProxyHistory{}).
		Where("action = ? AND created_at >= ?", "created", today).
		Count(&todayCreated).Error; err == nil {
		stats["today_created"] = todayCreated
	}

	return stats, nil
}
