package handler

import (
	"context"
	"go-shortener-prod/internal/api"
	"go-shortener-prod/internal/config"
	"go-shortener-prod/internal/worker"
	"go-shortener-prod/pkg/base62"
	"log"
	"net/http"
	"time"

	"go-shortener-prod/internal/infra"
	"go-shortener-prod/internal/model"
	"go-shortener-prod/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type CreateReq struct {
	URL string `json:"url" binding:"required,url"`
}

// GenerateShortLink 生成接口
func GenerateShortLink(c *gin.Context) {

	var req CreateReq
	var code string

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.InvalidParams) //参数错误
		log.Printf("InvalidParams: %v", err)
		return
	}

	link := model.ShortLink{Original: req.URL}

	// 开启事务处理
	err := infra.DB.Transaction(func(tx *gorm.DB) error {
		// 1. 插入 MySQL 获取自增 ID
		if err := infra.DB.Create(&link).Error; err != nil {
			return err
		}

		// 2. ID -> ShortCode
		code = base62.Encode(link.ID)

		// 3. 更新短码回数据库
		infra.DB.Model(&link).Update("code", code)
		link.Code = code

		return nil
	})

	if err != nil {
		response.Fail(c, response.DBError) // 数据库错误
		log.Println("Generate Link Transaction Error:", err)
		return
	}

	// 4. 写入 Redis 缓存
	ctx := c.Request.Context()
	err = infra.RDB.Set(ctx, model.RedisKeyPrefix+code, link.Original, 24*time.Hour).Err()
	if err != nil {
		// 缓存写入失败只记录日志，不影响主流程返回
		log.Println("Redis set error:", err)
	}

	domain := config.Global.App.Domain

	resp := api.CreateShortLinkResp{
		Code:      code,
		ShortURL:  domain + link.Code,
		CreatedAt: link.CreatedAt.Format("2006-01-02 15:04:05"),
	}

	response.OK(c, resp)
}

// Redirect 跳转接口
func Redirect(c *gin.Context) {
	code := c.Param("code") // 例如 "Abc"

	// 1.通过数学计算还原出 ID
	// 这样即使只有 Redis 缓存（只有 URL），我们也能知道这个日志属于哪个 ID
	shortLinkID := base62.Decode(code)

	ctx := context.Background()

	// 2. 先查 Redis
	originalURL, err := infra.RDB.Get(ctx, model.RedisKeyPrefix+code).Result()

	// 3. 处理缓存未命中或异常
	if err != nil {
		if err != redis.Nil {
			log.Printf("[WARN] Redis error: %v", err)
		}

		// 降级查库
		var link model.ShortLink
		// 注意：这里查库其实可以用 ID 查 (Where id = ?)，比用 code 查索引更快
		if dbErr := infra.DB.First(&link, shortLinkID).Error; dbErr != nil {
			response.Fail(c, response.NotFound)
			return
		}
		originalURL = link.Original

		// 异步回填 Redis (防止阻塞跳转)
		go func() {
			// 使用新的 Context，防止请求结束 Context 销毁
			ctxTimeout, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			infra.RDB.Set(ctxTimeout, model.RedisKeyPrefix+code, originalURL, 24*time.Hour)
		}()
	}

	// 4. [异步] 记录访问日志
	// 我们只传 raw data，繁琐的解析交给 Worker
	worker.PushLog(model.VisitLog{
		ShortLinkID: shortLinkID, // 我们算出来的 ID
		IP:          c.ClientIP(),
		UserAgent:   c.Request.UserAgent(),
		AccessedAt:  time.Now(),
	})

	// 5. 302 跳转
	c.Redirect(http.StatusFound, originalURL)
}
