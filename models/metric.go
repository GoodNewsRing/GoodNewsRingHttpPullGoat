package models

import (
	"math"
	"math/rand"
	"time"
)

// Metric 指标数据模型
type Metric struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Value       float64 `json:"value"`
	Unit        string  `json:"unit"`
	DataType    string  `json:"data_type"`    // number, percentage, count
	MinValue    float64 `json:"min_value"`
	MaxValue    float64 `json:"max_value"`
	ChangeRate  float64 `json:"change_rate"`  // 变化率 (每秒变化量)
	AuthToken   string  `json:"auth_token"`   // 认证令牌
	Format      string  `json:"format"`       // json, xml
	Active      bool    `json:"active"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
	LastValue   float64 `json:"-"`            // 上次的值，用于计算变化
	LastUpdate  time.Time `json:"-"`          // 上次更新时间
}

// CreateMetricRequest 创建指标请求
type CreateMetricRequest struct {
	Name        string  `json:"name" binding:"required"`
	Description string  `json:"description"`
	Unit        string  `json:"unit"`
	DataType    string  `json:"data_type"`
	MinValue    float64 `json:"min_value"`
	MaxValue    float64 `json:"max_value"`
	ChangeRate  float64 `json:"change_rate"`
	AuthToken   string  `json:"auth_token"`
	Format      string  `json:"format"`
	Active      bool    `json:"active"`
}

// UpdateMetricRequest 更新指标请求
type UpdateMetricRequest struct {
	Name        *string  `json:"name"`
	Description *string  `json:"description"`
	Unit        *string  `json:"unit"`
	DataType    *string  `json:"data_type"`
	MinValue    *float64 `json:"min_value"`
	MaxValue    *float64 `json:"max_value"`
	ChangeRate  *float64 `json:"change_rate"`
	AuthToken   *string  `json:"auth_token"`
	Format      *string  `json:"format"`
	Active      *bool    `json:"active"`
}

// MetricResponse API响应格式
type MetricResponse struct {
	Value     float64 `json:"value"`
	Unit      string  `json:"unit,omitempty"`
	Timestamp string  `json:"timestamp"`
	Message   string  `json:"message,omitempty"`
}

// MetricListResponse 指标列表响应
type MetricListResponse struct {
	Metrics []Metric `json:"metrics"`
	Total   int      `json:"total"`
}

// NewMetric 创建新指标
func NewMetric(req CreateMetricRequest) *Metric {
	now := time.Now()
	
	// 设置默认值
	if req.DataType == "" {
		req.DataType = "number"
	}
	if req.Format == "" {
		req.Format = "json"
	}
	if req.MinValue == 0 && req.MaxValue == 0 {
		req.MinValue = 0
		req.MaxValue = 1000
	}
	if req.ChangeRate == 0 {
		req.ChangeRate = 1.0 // 默认每秒变化1
	}
	
	// 生成初始值
	initialValue := req.MinValue + rand.Float64()*(req.MaxValue-req.MinValue)
	
	return &Metric{
		Name:        req.Name,
		Description: req.Description,
		Value:       initialValue,
		Unit:        req.Unit,
		DataType:    req.DataType,
		MinValue:    req.MinValue,
		MaxValue:    req.MaxValue,
		ChangeRate:  req.ChangeRate,
		AuthToken:   req.AuthToken,
		Format:      req.Format,
		Active:      req.Active,
		CreatedAt:   now.Format("2006/1/2 15:04:05"),
		UpdatedAt:   now.Format("2006/1/2 15:04:05"),
		LastValue:   initialValue,
		LastUpdate:  now,
	}
}

// UpdateValue 更新指标值（模拟数据变化）
func (m *Metric) UpdateValue() {
	if !m.Active {
		return
	}
	
	now := time.Now()
	elapsed := now.Sub(m.LastUpdate).Seconds()
	
	// 计算变化量
	change := m.ChangeRate * elapsed
	
	// 添加随机波动 (±20%)
	randomFactor := 0.8 + rand.Float64()*0.4
	change *= randomFactor
	
	// 随机决定增加还是减少
	if rand.Float64() < 0.5 {
		change = -change
	}
	
	// 更新值
	newValue := m.Value + change
	
	// 确保值在范围内
	if newValue < m.MinValue {
		newValue = m.MinValue + rand.Float64()*(m.MaxValue-m.MinValue)*0.1
	} else if newValue > m.MaxValue {
		newValue = m.MaxValue - rand.Float64()*(m.MaxValue-m.MinValue)*0.1
	}
	
	m.LastValue = m.Value
	m.Value = newValue
	m.LastUpdate = now
	m.UpdatedAt = now.Format("2006/1/2 15:04:05")
}

// GetFormattedValue 获取格式化的值
func (m *Metric) GetFormattedValue() float64 {
	// 根据数据类型格式化值
	switch m.DataType {
	case "percentage":
		return math.Round(m.Value*100) / 100 // 保留2位小数
	case "count":
		return math.Round(m.Value) // 整数
	default:
		return math.Round(m.Value*1000) / 1000 // 保留3位小数
	}
}

// ToResponse 转换为API响应格式
func (m *Metric) ToResponse() MetricResponse {
	return MetricResponse{
		Value:     m.GetFormattedValue(),
		Unit:      m.Unit,
		Timestamp: time.Now().Format("2006-01-02T15:04:05Z07:00"),
		Message:   "Data retrieved successfully",
	}
}

// Update 更新指标配置
func (m *Metric) Update(req UpdateMetricRequest) {
	now := time.Now()
	
	if req.Name != nil {
		m.Name = *req.Name
	}
	if req.Description != nil {
		m.Description = *req.Description
	}
	if req.Unit != nil {
		m.Unit = *req.Unit
	}
	if req.DataType != nil {
		m.DataType = *req.DataType
	}
	if req.MinValue != nil {
		m.MinValue = *req.MinValue
	}
	if req.MaxValue != nil {
		m.MaxValue = *req.MaxValue
	}
	if req.ChangeRate != nil {
		m.ChangeRate = *req.ChangeRate
	}
	if req.AuthToken != nil {
		m.AuthToken = *req.AuthToken
	}
	if req.Format != nil {
		m.Format = *req.Format
	}
	if req.Active != nil {
		m.Active = *req.Active
	}
	
	m.UpdatedAt = now.Format("2006/1/2 15:04:05")
}
