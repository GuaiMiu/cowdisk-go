package response

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"backend/internal/errs"
)

type Body struct {
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
	Timestamp string      `json:"timestamp"`
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Body{
		Code:      int(errs.CodeOK),
		Message:   errs.Message(errs.CodeOK),
		Data:      data,
		Timestamp: time.Now().Format(time.RFC3339),
	})
}

func Fail(c *gin.Context, httpStatus int, code errs.Code, message string) {
	if message == "" {
		message = errs.Message(code)
	}
	c.JSON(httpStatus, Body{
		Code:      int(code),
		Message:   message,
		Timestamp: time.Now().Format(time.RFC3339),
	})
}

