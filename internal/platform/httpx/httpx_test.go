package httpx_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/config"
	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/httpx"
	"github.com/Caknoooo/go-gin-clean-starter/internal/testkit"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCORS(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for name, tc := range map[string]struct {
		allowed             []string
		origin, credentials string
	}{
		"any origin":      {[]string{"*"}, "*", ""},
		"listed origin":   {[]string{"https://app.test"}, "https://app.test", "true"},
		"unlisted origin": {[]string{"https://else.test"}, "", ""},
	} {
		t.Run(name, func(t *testing.T) {
			router := gin.New()
			router.Use(httpx.CORS(tc.allowed))
			request := httptest.NewRequest(http.MethodOptions, "/", nil)
			request.Header.Set("Origin", "https://app.test")
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, request)

			assert.Equal(t, http.StatusNoContent, recorder.Code)
			assert.Equal(t, tc.origin, recorder.Header().Get("Access-Control-Allow-Origin"))
			assert.Equal(t, tc.credentials, recorder.Header().Get("Access-Control-Allow-Credentials"))
		})
	}
}

func TestServeReturnsBindError(t *testing.T) {
	err := httpx.Serve(t.Context(), config.HTTP{Port: "-1"}, http.NotFoundHandler(), testkit.Logger())
	assert.Error(t, err)
}

func TestServeStopsWhenContextEnds(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		done <- httpx.Serve(ctx, config.HTTP{Port: "0", ShutdownTimeout: time.Second}, http.NotFoundHandler(), testkit.Logger())
	}()
	cancel()
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("server did not stop")
	}
}
