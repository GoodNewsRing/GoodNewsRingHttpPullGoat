package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/GoodNewsRing/GoodNewsRingHttpPullGoat/models"
	"github.com/GoodNewsRing/GoodNewsRingHttpPullGoat/services"
	"github.com/gin-gonic/gin"
)

func setupAPI() (*gin.Engine, *services.MetricService) {
	gin.SetMode(gin.TestMode)
	svc := services.NewMetricService()
	h := NewAPIHandler(svc)
	r := gin.New()
	api := r.Group("/api")
	api.GET("/health", h.HealthCheck)
	api.GET("/metrics", h.GetAllMetrics)
	api.POST("/metrics", h.CreateMetric)
	api.GET("/metrics/:id", h.GetMetric)
	api.PUT("/metrics/:id", h.UpdateMetric)
	api.DELETE("/metrics/:id", h.DeleteMetric)
	api.GET("/metrics/:id/value", h.GetMetricValue)
	return r, svc
}

func perform(r *gin.Engine, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	var buf *bytes.Reader
	if body == "" {
		buf = bytes.NewReader(nil)
	} else {
		buf = bytes.NewReader([]byte(body))
	}
	req := httptest.NewRequest(method, path, buf)
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestHealthCheck(t *testing.T) {
	r, _ := setupAPI()
	w := perform(r, http.MethodGet, "/api/health", "", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("health status = %d", w.Code)
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("health response is not valid JSON: %v", err)
	}
	if resp["status"] != "healthy" {
		t.Errorf("status = %v, want healthy", resp["status"])
	}
	if _, ok := resp["timestamp"].(float64); !ok {
		t.Errorf("timestamp should be a number, got %T", resp["timestamp"])
	}
}

func TestGetAllMetricsSingleJSONBody(t *testing.T) {
	r, _ := setupAPI()
	w := perform(r, http.MethodGet, "/api/metrics", "", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}

	// 之前这里写了两次 c.JSON，响应体会是两段 JSON 拼接，第一次 Unmarshal 就会失败。
	dec := json.NewDecoder(bytes.NewReader(w.Body.Bytes()))
	var first map[string]interface{}
	if err := dec.Decode(&first); err != nil {
		t.Fatalf("first JSON decode failed: %v", err)
	}
	if dec.More() {
		t.Error("response contains more than one JSON document")
	}
	if _, hasToken := first["metrics"].([]interface{})[0].(map[string]interface{})["auth_token"]; hasToken {
		t.Error("auth_token must not be exposed by the public list endpoint")
	}
}

func TestGetMetricAuthAndStatus(t *testing.T) {
	r, svc := setupAPI()

	// 非法 ID
	w := perform(r, http.MethodGet, "/api/metrics/abc", "", nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("invalid id status = %d, want 400", w.Code)
	}

	// 需要 token 的指标（默认第 4 个设置了 secure-token-123）
	w = perform(r, http.MethodGet, "/api/metrics/4", "", nil)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("missing token status = %d, want 401", w.Code)
	}

	w = perform(r, http.MethodGet, "/api/metrics/4", "", map[string]string{"X-API-Token": "secure-token-123"})
	if w.Code != http.StatusOK {
		t.Errorf("valid X-API-Token status = %d, want 200", w.Code)
	}

	w = perform(r, http.MethodGet, "/api/metrics/4", "", map[string]string{"Authorization": "secure-token-123"})
	if w.Code != http.StatusOK {
		t.Errorf("valid Authorization status = %d, want 200", w.Code)
	}

	// 停用指标 -> 503
	inactive := false
	_, _ = svc.UpdateMetric(1, models.UpdateMetricRequest{Active: &inactive})
	w = perform(r, http.MethodGet, "/api/metrics/1", "", nil)
	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("inactive metric status = %d, want 503", w.Code)
	}

	// 不存在的指标先过认证（ValidateAuth 对未知 id 返回 false），因此是 401
	// 而不是 404——这是现有 handler 的既有行为，测试如实锁定。
	w = perform(r, http.MethodGet, "/api/metrics/999999", "", nil)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("missing metric status = %d, want 401", w.Code)
	}
}

func TestCreateUpdateDeleteMetric(t *testing.T) {
	r, _ := setupAPI()

	// 非法 body
	w := perform(r, http.MethodPost, "/api/metrics", `{bad`, nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("bad body status = %d, want 400", w.Code)
	}

	w = perform(r, http.MethodPost, "/api/metrics", `{"name":"svc"}`, nil)
	if w.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want 201", w.Code)
	}

	w = perform(r, http.MethodPut, "/api/metrics/abc", `{}`, nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("update invalid id status = %d, want 400", w.Code)
	}

	w = perform(r, http.MethodPut, "/api/metrics/6", `{bad`, nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("update bad body status = %d, want 400", w.Code)
	}

	w = perform(r, http.MethodPut, "/api/metrics/6", `{"name":"renamed"}`, nil)
	if w.Code != http.StatusOK {
		t.Errorf("update status = %d, want 200", w.Code)
	}

	w = perform(r, http.MethodPut, "/api/metrics/999999", `{"name":"x"}`, nil)
	if w.Code != http.StatusNotFound {
		t.Errorf("update missing status = %d, want 404", w.Code)
	}

	w = perform(r, http.MethodDelete, "/api/metrics/abc", "", nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("delete invalid id status = %d, want 400", w.Code)
	}

	w = perform(r, http.MethodDelete, "/api/metrics/999999", "", nil)
	if w.Code != http.StatusNotFound {
		t.Errorf("delete missing status = %d, want 404", w.Code)
	}

	w = perform(r, http.MethodDelete, "/api/metrics/6", "", nil)
	if w.Code != http.StatusOK {
		t.Errorf("delete status = %d, want 200", w.Code)
	}
}

func TestGetMetricValue(t *testing.T) {
	r, _ := setupAPI()

	w := perform(r, http.MethodGet, "/api/metrics/abc/value", "", nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("invalid id status = %d, want 400", w.Code)
	}

	w = perform(r, http.MethodGet, "/api/metrics/4/value", "", nil)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("unauthorized value status = %d, want 401", w.Code)
	}

	w = perform(r, http.MethodGet, "/api/metrics/4/value", "", map[string]string{"X-API-Token": "secure-token-123"})
	if w.Code != http.StatusOK {
		t.Errorf("value status = %d, want 200", w.Code)
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("value response invalid: %v", err)
	}
	if _, ok := resp["value"]; !ok {
		t.Error("value field missing")
	}

	w = perform(r, http.MethodGet, "/api/metrics/999999/value", "", nil)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("missing value status = %d, want 401", w.Code)
	}
}
