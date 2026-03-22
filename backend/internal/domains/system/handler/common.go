package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"backend/internal/errs"
	"backend/internal/response"

	"github.com/gin-gonic/gin"
)

func (h *Handler) failServiceError(c *gin.Context, err error, fallbackMessage string) {
	slog.Error("system handler request failed",
		"path", c.FullPath(),
		"method", c.Request.Method,
		"message", fallbackMessage,
		"error", err,
	)

	var bizErr *errs.Error
	if errors.As(err, &bizErr) {
		response.Fail(c, errs.HTTPStatus(bizErr.Code), bizErr.Code, bizErr.Message)
		return
	}
	response.Fail(c, http.StatusInternalServerError, errs.CodeInternal, fallbackMessage)
}
