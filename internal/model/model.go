package model

import (
	"time"
)

// RedisKeyPrefix 定义缓存前缀
const RedisKeyPrefix = "short_link:"

// ShortLink 短链接主表
type ShortLink struct {
	ID        uint64 `gorm:"primaryKey"` // 自增ID
	Code      string `gorm:"uniqueIndex;type:varchar(10)"`
	Original  string `gorm:"type:text"`
	CreatedAt time.Time
}

// VisitLog 访问日志表
type VisitLog struct {
	ID          uint64 `gorm:"primaryKey"`
	ShortLinkID uint64 `gorm:"index"`
	IP          string `gorm:"type:varchar(50)"`
	UserAgent   string `gorm:"type:varchar(1024)"`

	Browser    string `gorm:"type:varchar(50)"` // e.g. Chrome
	OS         string `gorm:"type:varchar(50)"` // e.g. iOS
	DeviceType string `gorm:"type:varchar(20)"` // e.g. Mobile/PC

	AccessedAt time.Time `gorm:"autoCreateTime;index:idx_time"` // 加时间索引，方便按天查询
}
