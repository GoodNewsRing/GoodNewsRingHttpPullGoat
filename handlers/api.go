package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/GoodNewsRing/GoodNewsRingHttpPullGoat/models"
	"github.com/GoodNewsRing/GoodNewsRingHttpPullGoat/services"
)

// APIHandler API处理器
type APIHandler struct {
	metricService *services.MetricService
}

// NewAPIHandler 创建新的API处理器
func NewAPIHandler(metricService *services.MetricService) *APIHandler {
	return &APIHandler{
		metricService: metricService,
	}
}

// GetMetric 获取指定指标的数据
// GET /api/metrics/:id
func (h *APIHandler) GetMetric(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid metric ID",
		})
		return
	}
	
	// 检查认证
	authToken := c.GetHeader("Authorization")
	if authToken == "" {
		authToken = c.GetHeader("X-API-Token")
	}
	
	if !h.metricService.ValidateAuth(id, authToken) {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Unauthorized: Invalid or missing authentication token",
		})
		return
	}
	
	metric, exists := h.metricService.GetMetric(id)
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Metric not found",
		})
		return
	}
	
	if !metric.Active {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Metric is not active",
		})
		return
	}
	
	// 返回指标数据
	response := metric.ToResponse()
	c.JSON(http.StatusOK, response)
}

// GetAllMetrics 获取所有指标列表
// GET /api/metrics
func (h *APIHandler) GetAllMetrics(c *gin.Context) {
	metrics := h.metricService.GetAllMetrics()
	
	// 过滤掉敏感信息
	publicMetrics := make([]gin.H, 0, len(metrics))
	for _, metric := range metrics {
		publicMetrics = append(publicMetrics, gin.H{
			"id":          metric.ID,
			"name":        metric.Name,
			"description": metric.Description,
			"unit":        metric.Unit,
			"data_type":   metric.DataType,
			"format":      metric.Format,
			"active":      metric.Active,
			"auth_required": metric.AuthToken != "",
		})
	}
	
	c.JSON(http.StatusOK, models.MetricListResponse{
		Metrics: nil, // 不返回完整的指标数据
		Total:   len(metrics),
	})
	
	// 返回简化的响应
	c.JSON(http.StatusOK, gin.H{
		"metrics": publicMetrics,
		"total":   len(metrics),
	})
}

// CreateMetric 创建新指标
// POST /api/metrics
func (h *APIHandler) CreateMetric(c *gin.Context) {
	var req models.CreateMetricRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body: " + err.Error(),
		})
		return
	}
	
	metric := h.metricService.CreateMetric(req)
	c.JSON(http.StatusCreated, metric)
}

// UpdateMetric 更新指标
// PUT /api/metrics/:id
func (h *APIHandler) UpdateMetric(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid metric ID",
		})
		return
	}
	
	var req models.UpdateMetricRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body: " + err.Error(),
		})
		return
	}
	
	metric, exists := h.metricService.UpdateMetric(id, req)
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Metric not found",
		})
		return
	}
	
	c.JSON(http.StatusOK, metric)
}

// DeleteMetric 删除指标
// DELETE /api/metrics/:id
func (h *APIHandler) DeleteMetric(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid metric ID",
		})
		return
	}
	
	if !h.metricService.DeleteMetric(id) {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Metric not found",
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"message": "Metric deleted successfully",
	})
}

// GetMetricValue 获取指标值（简化版本，只返回数值）
// GET /api/metrics/:id/value
func (h *APIHandler) GetMetricValue(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid metric ID",
		})
		return
	}
	
	// 检查认证
	authToken := c.GetHeader("Authorization")
	if authToken == "" {
		authToken = c.GetHeader("X-API-Token")
	}
	
	if !h.metricService.ValidateAuth(id, authToken) {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Unauthorized",
		})
		return
	}
	
	metric, exists := h.metricService.GetMetric(id)
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Metric not found",
		})
		return
	}
	
	if !metric.Active {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Metric is not active",
		})
		return
	}
	
	// 只返回数值
	c.JSON(http.StatusOK, gin.H{
		"value": metric.GetFormattedValue(),
	})
}

// HealthCheck 健康检查
// GET /api/health
func (h *APIHandler) HealthCheck(c *gin.Context) {
	metrics := h.metricService.GetAllMetrics()
	activeCount := 0
	for _, metric := range metrics {
		if metric.Active {
			activeCount++
		}
	}
	
	c.JSON(http.StatusOK, gin.H{
		"status":         "healthy",
		"total_metrics":  len(metrics),
		"active_metrics": activeCount,
		"timestamp":      gin.H{},
	})
}
