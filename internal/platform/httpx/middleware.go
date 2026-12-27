package httpx

import (
	"log/slog"
	"net/http"
	"slices"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	requestIDHeader    = "X-Request-ID"
	maxRequestIDLength = 128

	allowedHeaders = "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With, X-Request-ID"
	allowedMethods = "POST, HEAD, PATCH, OPTIONS, GET, PUT, DELETE"
)

func RequestID() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		id := ctx.GetHeader(requestIDHeader)
		if id == "" || len(id) > maxRequestIDLength {
			id = uuid.NewString()
		}
		ctx.Set(requestIDHeader, id)
		ctx.Header(requestIDHeader, id)
		ctx.Next()
	}
}

func AccessLog(logger *slog.Logger) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		started := time.Now()
		ctx.Next()

		level := slog.LevelInfo
		attributes := []slog.Attr{
			slog.String("request_id", ctx.GetString(requestIDHeader)),
			slog.String("method", ctx.Request.Method),
			slog.String("path", ctx.Request.URL.Path),
			slog.Int("status", ctx.Writer.Status()),
			slog.Duration("latency", time.Since(started)),
			slog.String("client_ip", ctx.ClientIP()),
		}
		if ctx.Writer.Status() >= http.StatusInternalServerError {
			level = slog.LevelError
			attributes = append(attributes, slog.Any("errors", ctx.Errors.Errors()))
		}
		logger.LogAttrs(ctx.Request.Context(), level, "http request", attributes...)
	}
}

func CORS(origins []string) gin.HandlerFunc {
	allowAny := slices.Contains(origins, "*")
	return func(ctx *gin.Context) {
		origin := ctx.GetHeader("Origin")
		switch {
		case allowAny:
			ctx.Header("Access-Control-Allow-Origin", "*")
		case slices.Contains(origins, origin):
			ctx.Header("Access-Control-Allow-Origin", origin)
			ctx.Header("Access-Control-Allow-Credentials", "true")
		}
		if !allowAny {
			ctx.Header("Vary", "Origin")
		}
		ctx.Header("Access-Control-Allow-Headers", allowedHeaders)
		ctx.Header("Access-Control-Allow-Methods", allowedMethods)

		if ctx.Request.Method == http.MethodOptions {
			ctx.AbortWithStatus(http.StatusNoContent)
			return
		}
		ctx.Next()
	}
}
