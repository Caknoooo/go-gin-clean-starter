package httpx

import (
	"net/http"

	"github.com/Caknoooo/go-gin-clean-starter/internal/shared/fault"
	"github.com/gin-gonic/gin"
)

const (
	messageInvalidBody   = "failed get data from body"
	messageRequestFailed = "failed proses request"
	messageInternal      = "internal server error"
)

type Response struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Error   any    `json:"error,omitempty"`
	Data    any    `json:"data,omitempty"`
	Meta    any    `json:"meta,omitempty"`
}

func OK(ctx *gin.Context, message string, data any) {
	ctx.JSON(http.StatusOK, Response{Status: true, Message: message, Data: data})
}

func Fail(ctx *gin.Context, status int, message string, err error) {
	detail, known := fault.Message(err)
	if !known {
		_ = ctx.Error(err)
		status, detail = http.StatusInternalServerError, messageInternal
	}
	abort(ctx, status, message, detail)
}

func Bind[T any](ctx *gin.Context) (T, bool) {
	var request T
	if err := ctx.ShouldBind(&request); err != nil {
		abort(ctx, http.StatusBadRequest, messageInvalidBody, err.Error())
		return request, false
	}
	return request, true
}

func abort(ctx *gin.Context, status int, message, detail string) {
	ctx.AbortWithStatusJSON(status, Response{Message: message, Error: detail})
}
