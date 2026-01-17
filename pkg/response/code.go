package response

// 1. 定义错误码 (const 代替 Enum)
const (
	Success = 0
	Error   = 10000 // 通用错误

	// 模块级错误码
	InvalidParams = 10001
	DBError       = 10002
	RedisError    = 10003
	NotFound      = 10004
)

// 2. 定义错误码对应的消息 (Map)
var msgFlags = map[int]string{
	Success:       "success",
	Error:         "系统繁忙，请稍后再试",
	InvalidParams: "请求参数错误",
	DBError:       "数据库操作异常",
	RedisError:    "缓存系统异常",
	NotFound:      "资源不存在",
}

// GetMsg 对外暴露的获取消息方法
func GetMsg(code int) string {
	msg, ok := msgFlags[code]
	if ok {
		return msg
	}
	return msgFlags[Error]
}
