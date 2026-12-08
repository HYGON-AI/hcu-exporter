// Copyright (c) 2026 Hygon Information Technology Co., Ltd.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"github.com/HYGON-AI/hcu-dcgm/v3/pkg/dcgm"
	"github.com/HYGON-AI/hcu-exporter/v3/pkg/slowmetrics"
	"github.com/golang/glog"
)

// collectSlowHCUMetrics runs PcieBw and the three sampled-usage calls for every
// device on one 4-worker pool. CU and Wave each call the driver once and fill
// both exported names. Failures are logged and stored as 0, matching the
// previous serial collectors.
func collectSlowHCUMetrics(deviceInfos []dcgm.DeviceInfo) map[int]map[string]float64 {
	devices := make([]int, 0, len(deviceInfos))
	for _, info := range deviceInfos {
		devices = append(devices, info.DvInd)
	}
	groups := slowmetrics.Plan(devices, metricsList)
	if len(groups) == 0 {
		return nil
	}
	for i := range groups {
		groups[i].Run = slowRunner(groups[i])
	}
	glog.V(3).Infof("slow metric pool: queries=%d workers=%d", len(groups), slowmetrics.Workers)
	return slowmetrics.Run(groups, slowmetrics.Workers)
}

func slowRunner(group slowmetrics.Group) func() map[string]float64 {
	device := group.Device
	metrics := append([]string(nil), group.Metrics...)
	switch group.API {
	case "PcieBw":
		return func() map[string]float64 {
			value, err := dcgm.PcieBw(device)
			if err != nil {
				glog.Errorf("Get Pciebw error: %v", err)
			}
			all := map[string]float64{
				"hcu_pciebw_mb":       float64(value.Sent + value.Received),
				"hcu_pcie_receive_mb": float64(value.Received),
				"hcu_pcie_sent_mb":    float64(value.Sent),
			}
			return pick(metrics, all)
		}
	case "HCUSampledUsage":
		return func() map[string]float64 {
			rate, err := dcgm.HCUSampledUsage(device, sampleDurationMsFlag)
			if err != nil {
				glog.Errorf("Get HCU Sampled Usage error: %v", err)
			}
			return pick(metrics, map[string]float64{"hcu_sampled_usage": rate})
		}
	case "HCUCUSampledUsage":
		return func() map[string]float64 {
			rate, err := dcgm.HCUCUSampledUsage(device, sampleDurationMsFlag)
			if err != nil {
				glog.Errorf("Get HCU CU Sampled Usage error: %v", err)
			}
			return pick(metrics, map[string]float64{
				"hcu_cu_sampled_usage": rate,
				"hcu_cu_util":          rate,
			})
		}
	case "HCUWaveSampledUsage":
		return func() map[string]float64 {
			rate, err := dcgm.HCUWaveSampledUsage(device, sampleDurationMsFlag)
			if err != nil {
				glog.Errorf("Get HCU Wave Sampled Usage error: %v", err)
			}
			return pick(metrics, map[string]float64{
				"hcu_wave_sampled_usage": rate,
				"hcu_wave_util":          rate,
			})
		}
	default:
		return func() map[string]float64 { return map[string]float64{} }
	}
}

func pick(metrics []string, all map[string]float64) map[string]float64 {
	out := make(map[string]float64, len(metrics))
	for _, metric := range metrics {
		out[metric] = all[metric]
	}
	return out
}

func mergeSlowMetrics(dst map[int]map[string]float64, src map[int]map[string]float64) {
	for device, values := range src {
		if dst[device] == nil {
			dst[device] = make(map[string]float64)
		}
		for metric, value := range values {
			dst[device][metric] = value
		}
	}
}
