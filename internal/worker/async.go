package worker

import (
	"log"
	"time"

	"go-shortener-prod/internal/config"
	"go-shortener-prod/internal/infra"
	"go-shortener-prod/internal/model"

	"github.com/mssola/user_agent" // 引入 UA 解析库
)

// jobChan 只声明，不初始化。初始化逻辑移到 InitWorker 中。
var jobChan chan model.VisitLog

// InitWorker 初始化并启动日志消费者
func InitWorker() {
	// 1. 读取配置 (带兜底默认值)
	queueSize := config.Global.App.LogQueueSize
	if queueSize <= 0 {
		queueSize = 2000
	}

	workerNum := config.Global.App.WorkerNum
	if workerNum <= 0 {
		workerNum = 3
	}

	// 2. 初始化 Channel
	jobChan = make(chan model.VisitLog, queueSize)

	// 3. 启动消费者
	log.Printf("Starting %d log workers...", workerNum)
	for i := 0; i < workerNum; i++ {
		go batchConsumer(i)
	}
}

// PushLog 对外提供的投递入口
func PushLog(logEntry model.VisitLog) {
	// 安全检查：防止 InitWorker 没调用就使用
	if jobChan == nil {
		log.Println("[ERROR] Worker not initialized")
		return
	}

	select {
	case jobChan <- logEntry:
		// 写入成功
	default:
		// 队列满，丢弃
		log.Println("[WARN] Log channel full, dropping log")
	}
}

// batchConsumer 消费者核心逻辑
func batchConsumer(workerID int) {
	// 读取配置
	batchSize := config.Global.App.LogBatchSize
	if batchSize <= 0 {
		batchSize = 100
	}

	flushInterval := config.Global.App.LogFlushInterval
	if flushInterval <= 0 {
		flushInterval = 2 * time.Second
	}

	// 本地缓冲区
	buffer := make([]model.VisitLog, 0, batchSize)

	// 定时器
	ticker := time.NewTicker(flushInterval)
	defer ticker.Stop()

	// 核心动作：清洗数据并入库
	flush := func() {
		if len(buffer) == 0 {
			return
		}

		// 数据清洗 (Data Enrichment)
		// 在入库前，解析 UserAgent，填充 Browser/OS/DeviceType
		for i := range buffer {
			ua := user_agent.New(buffer[i].UserAgent)

			browserName, _ := ua.Browser()
			buffer[i].Browser = browserName
			buffer[i].OS = ua.OS()

			if ua.Mobile() {
				buffer[i].DeviceType = "Mobile"
			} else {
				buffer[i].DeviceType = "PC"
			}
		}

		// 批量写入 MySQL
		if err := infra.DB.Create(&buffer).Error; err != nil {
			log.Printf("[ERROR] Worker %d batch insert failed: %v", workerID, err)
		} else {
			log.Printf("Worker %d flushed %d logs", workerID, len(buffer))
		}

		// 清空缓冲区
		buffer = buffer[:0]
	}

	// 循环监听
	for {
		select {
		case logEntry := <-jobChan:
			buffer = append(buffer, logEntry)
			if len(buffer) >= batchSize {
				flush()
				ticker.Reset(flushInterval)
			}
		case <-ticker.C:
			if len(buffer) > 0 {
				flush()
			}
		}
	}
}
