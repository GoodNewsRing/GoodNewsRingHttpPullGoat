package services

import (
	"log"
	"sync"
	"time"

	"github.com/GoodNewsRing/GoodNewsRingHttpPullGoat/models"
)

// MetricService 指标服务
type MetricService struct {
	metrics    map[int]*models.Metric
	nextID     int
	mutex      sync.RWMutex
	updateTicker *time.Ticker
	stopChan   chan bool
}

// NewMetricService 创建新的指标服务
func NewMetricService() *MetricService {
	service := &MetricService{
		metrics:  make(map[int]*models.Metric),
		nextID:   1,
		stopChan: make(chan bool),
	}
	
	// 创建一些默认指标
	service.createDefaultMetrics()
	
	return service
}

// StartUpdating 开始定期更新指标数据
func (s *MetricService) StartUpdating(interval time.Duration) {
	s.updateTicker = time.NewTicker(interval)
	
	go func() {
		for {
			select {
			case <-s.updateTicker.C:
				s.updateAllMetrics()
			case <-s.stopChan:
				return
			}
		}
	}()
	
	log.Printf("Metric data generator started with interval: %v", interval)
}

// StopUpdating 停止更新指标数据
func (s *MetricService) StopUpdating() {
	if s.updateTicker != nil {
		s.updateTicker.Stop()
	}
	s.stopChan <- true
	log.Println("Metric data generator stopped")
}

// updateAllMetrics 更新所有指标的数据
func (s *MetricService) updateAllMetrics() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	for _, metric := range s.metrics {
		metric.UpdateValue()
	}
}

// CreateMetric 创建新指标
func (s *MetricService) CreateMetric(req models.CreateMetricRequest) *models.Metric {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	metric := models.NewMetric(req)
	metric.ID = s.nextID
	s.metrics[s.nextID] = metric
	s.nextID++
	
	log.Printf("Created new metric: %s (ID: %d)", metric.Name, metric.ID)
	return metric
}

// GetMetric 获取指标
func (s *MetricService) GetMetric(id int) (*models.Metric, bool) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	
	metric, exists := s.metrics[id]
	return metric, exists
}

// GetAllMetrics 获取所有指标
func (s *MetricService) GetAllMetrics() []*models.Metric {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	
	metrics := make([]*models.Metric, 0, len(s.metrics))
	for _, metric := range s.metrics {
		metrics = append(metrics, metric)
	}
	
	return metrics
}

// UpdateMetric 更新指标
func (s *MetricService) UpdateMetric(id int, req models.UpdateMetricRequest) (*models.Metric, bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	metric, exists := s.metrics[id]
	if !exists {
		return nil, false
	}
	
	metric.Update(req)
	log.Printf("Updated metric: %s (ID: %d)", metric.Name, metric.ID)
	return metric, true
}

// DeleteMetric 删除指标
func (s *MetricService) DeleteMetric(id int) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	if metric, exists := s.metrics[id]; exists {
		delete(s.metrics, id)
		log.Printf("Deleted metric: %s (ID: %d)", metric.Name, metric.ID)
		return true
	}
	
	return false
}

// ValidateAuth 验证认证令牌
func (s *MetricService) ValidateAuth(id int, token string) bool {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	
	metric, exists := s.metrics[id]
	if !exists {
		return false
	}
	
	// 如果指标没有设置认证令牌，则不需要验证
	if metric.AuthToken == "" {
		return true
	}
	
	return metric.AuthToken == token
}

// createDefaultMetrics 创建默认指标
func (s *MetricService) createDefaultMetrics() {
	defaultMetrics := []models.CreateMetricRequest{
		{
			Name:        "CPU使用率",
			Description: "服务器CPU使用率百分比",
			Unit:        "%",
			DataType:    "percentage",
			MinValue:    0,
			MaxValue:    100,
			ChangeRate:  2.0,
			AuthToken:   "",
			Format:      "json",
			Active:      true,
		},
		{
			Name:        "内存使用量",
			Description: "服务器内存使用量",
			Unit:        "GB",
			DataType:    "number",
			MinValue:    0,
			MaxValue:    32,
			ChangeRate:  0.5,
			AuthToken:   "",
			Format:      "json",
			Active:      true,
		},
		{
			Name:        "网络流量",
			Description: "网络入站流量",
			Unit:        "Mbps",
			DataType:    "number",
			MinValue:    0,
			MaxValue:    1000,
			ChangeRate:  10.0,
			AuthToken:   "",
			Format:      "json",
			Active:      true,
		},
		{
			Name:        "在线用户数",
			Description: "当前在线用户数量",
			Unit:        "人",
			DataType:    "count",
			MinValue:    0,
			MaxValue:    10000,
			ChangeRate:  50.0,
			AuthToken:   "secure-token-123",
			Format:      "json",
			Active:      true,
		},
		{
			Name:        "数据库连接数",
			Description: "数据库活跃连接数",
			Unit:        "个",
			DataType:    "count",
			MinValue:    0,
			MaxValue:    500,
			ChangeRate:  5.0,
			AuthToken:   "",
			Format:      "json",
			Active:      true,
		},
	}
	
	for _, req := range defaultMetrics {
		metric := models.NewMetric(req)
		metric.ID = s.nextID
		s.metrics[s.nextID] = metric
		s.nextID++
	}
	
	log.Printf("Created %d default metrics", len(defaultMetrics))
}
