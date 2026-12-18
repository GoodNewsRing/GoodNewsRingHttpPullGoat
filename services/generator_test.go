package services

import (
	"testing"
	"time"

	"github.com/GoodNewsRing/GoodNewsRingHttpPullGoat/models"
)

func TestNewMetricServiceSeedsDefaults(t *testing.T) {
	s := NewMetricService()
	metrics := s.GetAllMetrics()
	if len(metrics) != 5 {
		t.Fatalf("default metrics = %d, want 5", len(metrics))
	}
	if s.nextID != 6 {
		t.Errorf("nextID = %d, want 6", s.nextID)
	}
}

func TestCreateGetUpdateDelete(t *testing.T) {
	s := NewMetricService()

	m := s.CreateMetric(models.CreateMetricRequest{Name: "custom"})
	if m.ID <= 0 {
		t.Fatalf("created metric ID = %d", m.ID)
	}

	if _, ok := s.GetMetric(m.ID); !ok {
		t.Error("GetMetric should find created metric")
	}
	if _, ok := s.GetMetric(999999); ok {
		t.Error("GetMetric should not find unknown metric")
	}

	name := "renamed"
	updated, ok := s.UpdateMetric(m.ID, models.UpdateMetricRequest{Name: &name})
	if !ok || updated.Name != "renamed" {
		t.Errorf("UpdateMetric = %+v, %v", updated, ok)
	}
	if _, ok := s.UpdateMetric(999999, models.UpdateMetricRequest{}); ok {
		t.Error("UpdateMetric should fail for unknown id")
	}

	if !s.DeleteMetric(m.ID) {
		t.Error("DeleteMetric should succeed")
	}
	if s.DeleteMetric(m.ID) {
		t.Error("DeleteMetric twice should return false")
	}
}

func TestValidateAuth(t *testing.T) {
	s := NewMetricService()

	// 没设置 token 的默认指标放行
	if !s.ValidateAuth(1, "") {
		t.Error("metric without token should accept empty token")
	}

	// 有 token 的指标校验
	token := "secret"
	s.CreateMetric(models.CreateMetricRequest{Name: "protected", AuthToken: token})
	id := s.nextID - 1
	if s.ValidateAuth(id, "wrong") {
		t.Error("wrong token should be rejected")
	}
	if !s.ValidateAuth(id, token) {
		t.Error("right token should be accepted")
	}

	// 不存在的指标一律拒绝
	if s.ValidateAuth(999999, "") {
		t.Error("unknown metric should reject")
	}
}

func TestUpdateAllMetrics(t *testing.T) {
	s := NewMetricService()
	before := make(map[int]float64)
	for _, m := range s.GetAllMetrics() {
		before[m.ID] = m.Value
		m.LastUpdate = m.LastUpdate.Add(-1)
	}

	s.updateAllMetrics()

	// 至少有指标发生变化（值有随机性，但时间间隔保证变化量非零）。
	changed := false
	for _, m := range s.GetAllMetrics() {
		if m.Value != before[m.ID] {
			changed = true
		}
	}
	if !changed {
		t.Error("expected at least one metric to change")
	}
}

func TestStartStopUpdating(t *testing.T) {
	// stopChan 是无缓冲通道且只发送一次，StopUpdating 只能调用一次；
	// 测两次 stop 只能自己起一个接收者，否则会永久阻塞。
	s := NewMetricService()
	s.StartUpdating(20 * time.Millisecond)
	time.Sleep(60 * time.Millisecond)
	s.StopUpdating()

	if s.updateTicker == nil {
		t.Error("ticker should be created")
	}

	// 直接对 bare 结构调用 StopUpdating，不调用构造函数（构造函数会起更新协程，
	// 再次 StopUpdating 会在无缓冲 stopChan 上永久阻塞，这才是原实现的真实行为）。
	second := &MetricService{metrics: map[int]*models.Metric{}, stopChan: make(chan bool)}
	done := make(chan struct{})
	go func() {
		second.StopUpdating()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		// 起一个接收者把阻塞的发送放掉。
		go func() { <-second.stopChan }()
		<-done
	}
}
