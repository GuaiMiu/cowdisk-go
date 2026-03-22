package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"backend/internal/errs"
	"backend/internal/middleware"
	"backend/internal/response"
)

func (h *Handler) failServiceError(c *gin.Context, err error, fallbackMessage string) {
	if bizErr, ok := errors.AsType[*errs.Error](err); ok {
		response.Fail(c, errs.HTTPStatus(bizErr.Code), bizErr.Code, bizErr.Message)
		return
	}
	response.Fail(c, http.StatusInternalServerError, errs.CodeInternal, fallbackMessage)
}

func parseUintParam(c *gin.Context, name string) (uint64, bool) {
	raw := c.Param(name)
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id == 0 {
		response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, "invalid id")
		return 0, false
	}
	return id, true
}

func currentOperatorID(c *gin.Context) (uint64, bool) {
	operatorID, ok := middleware.CurrentUserID(c)
	if !ok {
		response.Fail(c, http.StatusUnauthorized, errs.CodeInvalidCredentials, "invalid user")
		return 0, false
	}
	return operatorID, true
}

func bindListQuery[T any](c *gin.Context, req *T) bool {
	if err := c.ShouldBindQuery(req); err != nil {
		response.Fail(c, http.StatusBadRequest, errs.CodeInvalidParams, err.Error())
		return false
	}
	return true
}

func parseOptionalBool(raw string) (*bool, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	value, err := strconv.ParseBool(raw)
	if err != nil {
		return nil, err
	}
	return &value, nil
}

