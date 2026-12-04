package xray

import (
	"context"
	"testing"
	"time"
)

// TestHeartbeatFreshSecondsDefault 确认默认阈值仍是 120s（不设环境变量时）。
func TestHeartbeatFreshSecondsDefault(t *testing.T) {
	t.Setenv("PANEL_XRAY_HEARTBEAT_FRESH_SEC", "")
	if got := heartbeatFreshSeconds(); got != HeartbeatFreshSeconds {
		t.Fatalf("默认值应为 %d，实际 %d", HeartbeatFreshSeconds, got)
	}
}

// TestHeartbeatFreshSecondsEnvOverride 确认环境变量能覆盖阈值。
func TestHeartbeatFreshSecondsEnvOverride(t *testing.T) {
	t.Setenv("PANEL_XRAY_HEARTBEAT_FRESH_SEC", "300")
	if got := heartbeatFreshSeconds(); got != 300 {
		t.Fatalf("期望 300，实际 %d", got)
	}
}

// TestHeartbeatFreshSecondsInvalidFallsBack 确认非法/非正值回落到默认。
func TestHeartbeatFreshSecondsInvalidFallsBack(t *testing.T) {
	cases := []string{"abc", "0", "-5", "  "}
	for _, raw := range cases {
		t.Setenv("PANEL_XRAY_HEARTBEAT_FRESH_SEC", raw)
		if got := heartbeatFreshSeconds(); got != HeartbeatFreshSeconds {
			t.Fatalf("输入 %q 应回落 %d，实际 %d", raw, HeartbeatFreshSeconds, got)
		}
	}
}

// TestHealthCheckUsesConfigurableThreshold 确认 HealthCheck 用的是可配阈值而非写死的 120。
//
// 场景：心跳年龄 200s。默认阈值 120s → 离线；把阈值调到 300s → 在线。
// 这是 2026-12-05 迁移实战的核心诉求（迁移/换 IP 期间心跳中断 >120s 就被误判离线）。
func TestHealthCheckUsesConfigurableThreshold(t *testing.T) {
	last := time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)
	now := last.Add(200 * time.Second)

	newDriver := func() *Driver {
		return NewDriver(Config{
			NodeID:      1,
			NodeName:    "test",
			NodeHost:    "", // 空 host：tcpLatency 直接返回 0，不发起网络
			LastCheckAt: &last,
			Now:         func() time.Time { return now },
		})
	}

	// 默认 120s：200s 的心跳应判离线
	t.Setenv("PANEL_XRAY_HEARTBEAT_FRESH_SEC", "")
	h, err := newDriver().HealthCheck(context.Background())
	if err != nil {
		t.Fatalf("HealthCheck 报错：%v", err)
	}
	if h.OK {
		t.Fatalf("默认阈值 120s 下，200s 未上报应判离线，实际 online")
	}

	// 调到 300s：同样的 200s 心跳应判在线
	t.Setenv("PANEL_XRAY_HEARTBEAT_FRESH_SEC", "300")
	h, err = newDriver().HealthCheck(context.Background())
	if err != nil {
		t.Fatalf("HealthCheck 报错：%v", err)
	}
	if !h.OK {
		t.Fatalf("阈值 300s 下，200s 未上报应判在线，实际 offline（error=%s）", h.Error)
	}
}

// TestHealthCheckNoHeartbeat 确认从未注册（LastCheckAt 为 nil）仍判离线。
func TestHealthCheckNoHeartbeat(t *testing.T) {
	d := NewDriver(Config{
		NodeID:      1,
		NodeName:    "test",
		LastCheckAt: nil,
		Now:         time.Now,
	})
	h, err := d.HealthCheck(context.Background())
	if err != nil {
		t.Fatalf("HealthCheck 报错：%v", err)
	}
	if h.OK {
		t.Fatalf("无心跳应判离线，实际 online")
	}
}
