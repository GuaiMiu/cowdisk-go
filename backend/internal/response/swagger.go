package response

// ErrorBody 表示 Swagger 文档里的错误响应体。
type ErrorBody struct {
	Code      int    `json:"code"`
	Message   string `json:"message"`
	Timestamp string `json:"timestamp"`
}

