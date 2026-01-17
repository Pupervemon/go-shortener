package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response 基础结构体
type Response struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
}

// Result 统一返回方法
func Result(c *gin.Context, httpStatus int, code int, data interface{}) {
	c.JSON(httpStatus, Response{
		Code: code,
		Msg:  GetMsg(code),
		Data: data,
	})
}

// OK 成功快捷方法
func OK(c *gin.Context, data interface{}) {
	Result(c, http.StatusOK, Success, data)
}

// Fail 错误快捷方法
func Fail(c *gin.Context, code int) {
	Result(c, http.StatusOK, code, nil) // 业务错误通常 HTTP 状态码还是 200
}

// FailWithMsg 自定义错误信息
func FailWithMsg(c *gin.Context, code int, msg string) {
	c.JSON(http.StatusOK, Response{
		Code: code,
		Msg:  msg,
		Data: nil,
	})
}
