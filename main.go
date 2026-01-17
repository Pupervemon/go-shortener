package main

import (
	"go-shortener-prod/internal/config"
	"go-shortener-prod/internal/handler"
	"go-shortener-prod/internal/infra"
	"go-shortener-prod/internal/worker"

	"github.com/gin-gonic/gin"
)

func main() {

	config.InitConfig()

	// 1. 初始化依赖
	// MySQL
	infra.InitMySQL(config.Global.MySQL.DSN)

	// Redis
	infra.InitRedis(
		config.Global.Redis.Addr,
		config.Global.Redis.Password,
		config.Global.Redis.DB,
	)

	// 2. 启动后台消费者
	worker.InitWorker()

	// 3. 设置路由
	r := gin.Default()
	r.POST("/api/shorten", handler.GenerateShortLink)
	r.GET("/:code", handler.Redirect)

	// 4. 启动服务
	err := r.Run(config.Global.App.Port)
	if err != nil {
		return
	}
}
