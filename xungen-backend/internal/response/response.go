package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Body struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Body{
		Code: 0,
		Msg:  "ok",
		Data: data,
	})
}

func Fail(c *gin.Context, code int, msg string) {
	c.JSON(http.StatusOK, Body{
		Code: code,
		Msg:  msg,
		Data: nil,
	})
}

func FailWithStatus(c *gin.Context, status int, code int, msg string) {
	c.JSON(status, Body{
		Code: code,
		Msg:  msg,
		Data: nil,
	})
}

func Unauthorized(c *gin.Context) {
	FailWithStatus(c, http.StatusUnauthorized, http.StatusUnauthorized, "登录已失效")
}
