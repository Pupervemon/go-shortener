package infra

import (
	"context"
	"go-shortener-prod/internal/model"
	"log"

	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var (
	DB  *gorm.DB
	RDB *redis.Client
)

// InitMySQL 初始化 MySQL 连接
func InitMySQL(dsn string) {
	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("failed to connect mysql: " + err.Error())
	}

	// 自动建表/更新表结构
	DB.AutoMigrate(&model.ShortLink{}, &model.VisitLog{})
	log.Println("MySQL Connected & Migrated.")
}

// InitRedis 初始化 Redis 连接
func InitRedis(addr string, password string, db int) {
	RDB = redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password, // no password set
		DB:       db,       // use default DB
	})

	// 测试连接
	if err := RDB.Ping(context.Background()).Err(); err != nil {
		panic("failed to connect redis: " + err.Error())
	}
	log.Println("Redis Connected.")
}
