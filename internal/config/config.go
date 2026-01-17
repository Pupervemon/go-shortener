package config

import (
	"time"

	"github.com/spf13/viper"

	"log"
)

// Config 全局配置对象
// 变量名大写，对应 YAML 中的 key (Viper 会自动匹配 mapstructure tag 或大小写不敏感匹配)
type Config struct {
	App   AppConfig   `mapstructure:"app"`
	MySQL MySQLConfig `mapstructure:"mysql"`
	Redis RedisConfig `mapstructure:"redis"`
}

type AppConfig struct {
	Env       string `mapstructure:"env"`
	Port      string `mapstructure:"port"`
	Domain    string `mapstructure:"domain"`
	WorkerNum int    `mapstructure:"worker_num"`

	LogQueueSize     int           `mapstructure:"log_queue_size"`
	LogBatchSize     int           `mapstructure:"log_batch_size"`
	LogFlushInterval time.Duration `mapstructure:"log_flush_interval"`
}

type MySQLConfig struct {
	DSN     string `mapstructure:"dsn"`
	MaxIdle int    `mapstructure:"max_idle"`
	MaxOpen int    `mapstructure:"max_open"`
}

type RedisConfig struct {
	Addr     string `mapstructure:"addr"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
	PoolSize int    `mapstructure:"pool_size"`
}

// Global 全局变量，其他包直接用 config.Global.App.Domain
var Global Config

// InitConfig 初始化配置
func InitConfig() {
	viper.SetConfigName("config")   // 文件名 (不带后缀)
	viper.SetConfigType("yaml")     // 文件类型
	viper.AddConfigPath("./config") // 查找路径 (相对于 main.go)

	// 读取配置
	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("Error reading config file: %s", err)
	}

	// 将配置映射到结构体
	if err := viper.Unmarshal(&Global); err != nil {
		log.Fatalf("Unable to decode into struct: %v", err)
	}

	log.Println("Config loaded successfully.")
}
