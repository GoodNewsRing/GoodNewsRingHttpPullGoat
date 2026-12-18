package models

import "testing"

func TestNewMetricDefaults(t *testing.T) {
	m := NewMetric(CreateMetricRequest{Name: "cpu"})
	if m.DataType != "number" {
		t.Errorf("DataType = %q, want number", m.DataType)
	}
	if m.Format != "json" {
		t.Errorf("Format = %q, want json", m.Format)
	}
	if m.MaxValue != 1000 || m.MinValue != 0 {
		t.Errorf("range = [%v,%v], want [0,1000]", m.MinValue, m.MaxValue)
	}
	if m.ChangeRate != 1.0 {
		t.Errorf("ChangeRate = %v, want 1.0", m.ChangeRate)
	}
	if m.CreatedAt == "" || m.UpdatedAt == "" {
		t.Error("timestamps should be set")
	}
	if m.Value < m.MinValue || m.Value > m.MaxValue {
		t.Errorf("initial value %v out of range", m.Value)
	}
}

func TestNewMetricPreservesExplicitValues(t *testing.T) {
	m := NewMetric(CreateMetricRequest{
		Name: "mem", DataType: "percentage", Format: "xml",
		MinValue: -10, MaxValue: 10, ChangeRate: 3,
	})
	if m.DataType != "percentage" || m.Format != "xml" {
		t.Errorf("explicit values overwritten: %+v", m)
	}
	if m.MinValue != -10 || m.MaxValue != 10 || m.ChangeRate != 3 {
		t.Errorf("explicit numeric values overwritten: %+v", m)
	}
}

func TestUpdateValueOnlyWhenActive(t *testing.T) {
	m := NewMetric(CreateMetricRequest{Name: "x", MinValue: 0, MaxValue: 100, ChangeRate: 1})
	m.Active = false
	before := m.Value
	m.UpdateValue()
	if m.Value != before {
		t.Errorf("inactive metric value changed: %v -> %v", before, m.Value)
	}

	m.Active = true
	m.LastUpdate = m.LastUpdate.Add(-1)
	m.UpdateValue()
	if m.Value < m.MinValue || m.Value > m.MaxValue {
		t.Errorf("value %v out of range after update", m.Value)
	}
}

func TestUpdateValueClampsOutOfRange(t *testing.T) {
	m := NewMetric(CreateMetricRequest{Name: "x", MinValue: 0, MaxValue: 100, ChangeRate: 1000})
	m.Value = 0
	m.LastUpdate = m.LastUpdate.Add(-1)
	for i := 0; i < 50; i++ {
		m.UpdateValue()
	}
	if m.Value < m.MinValue || m.Value > m.MaxValue {
		t.Errorf("value %v escaped range [%v,%v]", m.Value, m.MinValue, m.MaxValue)
	}
}

func TestGetFormattedValueByDataType(t *testing.T) {
	cases := []struct {
		dataType string
		value    float64
		want     float64
	}{
		{"percentage", 12.3456, 12.35},
		{"count", 12.6, 13},
		{"number", 12.34567, 12.346},
		{"", 12.34567, 12.346},
	}
	for _, c := range cases {
		m := &Metric{Value: c.value, DataType: c.dataType}
		if got := m.GetFormattedValue(); got != c.want {
			t.Errorf("%s: GetFormattedValue(%v) = %v, want %v", c.dataType, c.value, got, c.want)
		}
	}
}

func TestToResponse(t *testing.T) {
	m := &Metric{Value: 42, Unit: "GB", DataType: "count"}
	resp := m.ToResponse()
	if resp.Value != 42 {
		t.Errorf("Value = %v, want 42", resp.Value)
	}
	if resp.Unit != "GB" {
		t.Errorf("Unit = %q, want GB", resp.Unit)
	}
	if resp.Timestamp == "" {
		t.Error("Timestamp should be set")
	}
	if resp.Message != "Data retrieved successfully" {
		t.Errorf("Message = %q", resp.Message)
	}
}

func TestUpdatePartial(t *testing.T) {
	m := NewMetric(CreateMetricRequest{Name: "old", Unit: "a", MinValue: 0, MaxValue: 10, ChangeRate: 1})
	name := "new"
	active := false
	maxV := 20.0
	m.Update(UpdateMetricRequest{Name: &name, MaxValue: &maxV, Active: &active})

	if m.Name != "new" {
		t.Errorf("Name = %q, want new", m.Name)
	}
	if m.MaxValue != 20 {
		t.Errorf("MaxValue = %v, want 20", m.MaxValue)
	}
	if m.Active {
		t.Error("Active should be false")
	}
	if m.Unit != "a" || m.MinValue != 0 || m.ChangeRate != 1 {
		t.Errorf("untouched fields changed: %+v", m)
	}
	if m.UpdatedAt == "" {
		t.Error("UpdatedAt should be set")
	}
}

func TestUpdateAllFields(t *testing.T) {
	m := NewMetric(CreateMetricRequest{Name: "a"})
	name, desc, unit, dataType, format, auth, active := "n", "d", "u", "count", "xml", "tk", true
	minV, maxV, change := 5.0, 50.0, 2.0
	m.Update(UpdateMetricRequest{
		Name: &name, Description: &desc, Unit: &unit, DataType: &dataType,
		MinValue: &minV, MaxValue: &maxV, ChangeRate: &change,
		AuthToken: &auth, Format: &format, Active: &active,
	})
	if m.Name != name || m.Description != desc || m.Unit != unit || m.DataType != dataType ||
		m.MinValue != minV || m.MaxValue != maxV || m.ChangeRate != change ||
		m.AuthToken != auth || m.Format != format || !m.Active {
		t.Errorf("all-field update not applied: %+v", m)
	}
}

func TestUpdateValueReachesMinBranch(t *testing.T) {
	// 构造一个值已低于最小值的指标，强制走下界修正分支并验证仍在范围内。
	m := &Metric{MinValue: 10, MaxValue: 20, ChangeRate: 1, Active: true, Value: 10}
	m.LastUpdate = m.LastUpdate.Add(-1)
	// 反复更新，随机增减都可能触发上下界分支。
	for i := 0; i < 200; i++ {
		m.UpdateValue()
		if m.Value < m.MinValue || m.Value > m.MaxValue {
			t.Fatalf("value %v escaped range", m.Value)
		}
	}
}
