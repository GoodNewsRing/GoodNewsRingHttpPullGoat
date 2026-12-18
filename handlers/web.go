package handlers

import (
	"net/http"

	"github.com/GoodNewsRing/GoodNewsRingHttpPullGoat/services"
	"github.com/gin-gonic/gin"
)

// WebHandler Web界面处理器
type WebHandler struct {
	metricService *services.MetricService
}

// NewWebHandler 创建新的Web处理器
func NewWebHandler(metricService *services.MetricService) *WebHandler {
	return &WebHandler{
		metricService: metricService,
	}
}

// Index 主页
func (h *WebHandler) Index(c *gin.Context) {
	c.HTML(http.StatusOK, "index.html", gin.H{
		"title": "HTTP拉取指标数据提供器",
	})
}

// GetMetricsData 获取指标数据（用于前端显示）
func (h *WebHandler) GetMetricsData(c *gin.Context) {
	metrics := h.metricService.GetAllMetrics()

	// 转换为前端需要的格式。auth_token 不能下发：这个 Web 接口没有任何
	// 认证，原样返回等于把指标读取凭证公开给任意访问者。
	metricsData := make([]gin.H, 0, len(metrics))
	for _, metric := range metrics {
		metricsData = append(metricsData, gin.H{
			"id":            metric.ID,
			"name":          metric.Name,
			"description":   metric.Description,
			"value":         metric.GetFormattedValue(),
			"unit":          metric.Unit,
			"data_type":     metric.DataType,
			"min_value":     metric.MinValue,
			"max_value":     metric.MaxValue,
			"change_rate":   metric.ChangeRate,
			"auth_required": metric.AuthToken != "",
			"format":        metric.Format,
			"active":        metric.Active,
			"created_at":    metric.CreatedAt,
			"updated_at":    metric.UpdatedAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"metrics": metricsData,
		"total":   len(metrics),
	})
}
