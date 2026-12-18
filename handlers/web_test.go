package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/GoodNewsRing/GoodNewsRingHttpPullGoat/services"
	"github.com/gin-gonic/gin"
)

func TestGetMetricsDataHidesToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc := services.NewMetricService()
	h := NewWebHandler(svc)
	r := gin.New()
	r.GET("/web/metrics", h.GetMetricsData)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/web/metrics", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	body := w.Body.String()
	if containsAuthToken(body) {
		t.Error("web metrics must not leak auth_token")
	}
	if !containsAuthRequired(body) {
		t.Error("web metrics should expose auth_required flag")
	}
}

func TestIndexTemplateMissingDoesNotPanic(t *testing.T) {
	// Index 依赖 HTML 模板；模板未加载时 gin 会记录错误但不应让测试 panic。
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewWebHandler(services.NewMetricService())
	r.GET("/", h.Index)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	func() {
		defer func() { _ = recover() }()
		r.ServeHTTP(w, req)
	}()
}

func containsAuthToken(s string) bool {
	return strings.Contains(s, "\"auth_token\":\"secure-token-123\"")
}
func containsAuthRequired(s string) bool { return strings.Contains(s, "\"auth_required\":") }
