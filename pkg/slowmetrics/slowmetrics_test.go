// Copyright (c) 2026 Hygon Information Technology Co., Ltd.
// SPDX-License-Identifier: Apache-2.0

package slowmetrics

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestPlanSharesAliasesAndSkipsDisabled(t *testing.T) {
	groups := Plan([]int{0, 3}, []string{
		"hcu_pciebw_mb", "hcu_pcie_sent_mb",
		"hcu_cu_util",
		"hcu_temp",
	})
	if len(groups) != 4 {
		t.Fatalf("groups=%d, want 4 (2 devices x PcieBw + CU)", len(groups))
	}
	if groups[0].Device != 0 || groups[0].API != "PcieBw" {
		t.Fatalf("first group = %+v", groups[0])
	}
	if len(groups[0].Metrics) != 2 || groups[0].Metrics[0] != "hcu_pciebw_mb" || groups[0].Metrics[1] != "hcu_pcie_sent_mb" {
		t.Fatalf("pcie metrics = %v", groups[0].Metrics)
	}
	if groups[1].API != "HCUCUSampledUsage" || len(groups[1].Metrics) != 1 || groups[1].Metrics[0] != "hcu_cu_util" {
		t.Fatalf("cu group = %+v", groups[1])
	}
	if groups[2].Device != 3 || groups[3].Device != 3 {
		t.Fatalf("second device groups = %+v %+v", groups[2], groups[3])
	}
}

func TestPlanHighSetIsFourCallsPerDevice(t *testing.T) {
	enabled := []string{
		"hcu_pciebw_mb", "hcu_pcie_sent_mb", "hcu_pcie_receive_mb",
		"hcu_sampled_usage",
		"hcu_cu_sampled_usage", "hcu_cu_util",
		"hcu_wave_sampled_usage", "hcu_wave_util",
		"hcu_cu_usage", "hcu_util_percent",
	}
	groups := Plan([]int{1}, enabled)
	if len(groups) != 4 {
		t.Fatalf("groups=%d, want 4", len(groups))
	}
	if groups[2].API != "HCUCUSampledUsage" || len(groups[2].Metrics) != 2 {
		t.Fatalf("cu group = %+v", groups[2])
	}
	if groups[3].API != "HCUWaveSampledUsage" || len(groups[3].Metrics) != 2 {
		t.Fatalf("wave group = %+v", groups[3])
	}
}

func TestRunCapsConcurrencyAndKeepsDeviceValues(t *testing.T) {
	var inflight atomic.Int32
	var maxInflight atomic.Int32
	groups := Plan([]int{0, 1}, []string{"hcu_sampled_usage", "hcu_cu_sampled_usage", "hcu_cu_util", "hcu_wave_sampled_usage", "hcu_wave_util"})
	if len(groups) != 6 {
		t.Fatalf("groups=%d, want 6", len(groups))
	}
	for i := range groups {
		device := groups[i].Device
		api := groups[i].API
		metrics := append([]string(nil), groups[i].Metrics...)
		groups[i].Run = func() map[string]float64 {
			now := inflight.Add(1)
			for {
				prev := maxInflight.Load()
				if now <= prev || maxInflight.CompareAndSwap(prev, now) {
					break
				}
			}
			time.Sleep(30 * time.Millisecond)
			inflight.Add(-1)
			out := make(map[string]float64, len(metrics))
			for _, metric := range metrics {
				out[metric] = float64(device*100) + float64(len(api))
			}
			return out
		}
	}
	start := time.Now()
	got := Run(groups, Workers)
	elapsed := time.Since(start)
	if maxInflight.Load() > Workers {
		t.Fatalf("max inflight=%d, workers=%d", maxInflight.Load(), Workers)
	}
	if maxInflight.Load() < 2 {
		t.Fatalf("max inflight=%d, want overlap", maxInflight.Load())
	}
	if elapsed < 40*time.Millisecond || elapsed > time.Second {
		t.Fatalf("elapsed=%s, want the 30ms tasks to overlap instead of being skipped or stuck", elapsed)
	}
	if got[0]["hcu_cu_util"] != got[0]["hcu_cu_sampled_usage"] {
		t.Fatalf("cu aliases diverged: %+v", got[0])
	}
	if got[0]["hcu_sampled_usage"] == got[1]["hcu_sampled_usage"] {
		t.Fatalf("device values collided: %+v", got)
	}
}
