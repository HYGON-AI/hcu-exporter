// Copyright (c) 2026 Hygon Information Technology Co., Ltd.
// SPDX-License-Identifier: Apache-2.0

// Package slowmetrics schedules the four ~1s HCU queries on one shared worker
// pool. Ordinary queries stay on the caller's serial path.
package slowmetrics

import (
	"strings"
	"sync"
)

// Workers is the single pool size for one collection round. It is not one pool
// per device and it is not scaled with the device count.
const Workers = 4

// Group is one device API call that may fill several metric names.
type Group struct {
	Device  int
	API     string
	Metrics []string
	// Run performs the device call and returns values for Metrics.
	// It must not write a shared map. Nil in plans produced by Plan.
	Run func() map[string]float64
}

// IsSlowMetric reports metrics served by the shared slow pool.
// hcu_cu_util shares HCUCUSampledUsage with hcu_cu_sampled_usage.
// hcu_wave_util shares HCUWaveSampledUsage with hcu_wave_sampled_usage.
func IsSlowMetric(name string) bool {
	switch strings.ToLower(name) {
	case "hcu_pciebw_mb", "hcu_pcie_receive_mb", "hcu_pcie_sent_mb",
		"hcu_sampled_usage",
		"hcu_cu_sampled_usage", "hcu_cu_util",
		"hcu_wave_sampled_usage", "hcu_wave_util":
		return true
	default:
		return false
	}
}

// Plan builds one group per enabled slow API. Disabled aliases are omitted,
// and a group is skipped when none of its metrics are enabled.
func Plan(devices []int, enabled []string) []Group {
	on := make(map[string]struct{}, len(enabled))
	for _, name := range enabled {
		on[strings.ToLower(name)] = struct{}{}
	}
	specs := []struct {
		api     string
		metrics []string
	}{
		{"PcieBw", []string{"hcu_pciebw_mb", "hcu_pcie_receive_mb", "hcu_pcie_sent_mb"}},
		{"HCUSampledUsage", []string{"hcu_sampled_usage"}},
		{"HCUCUSampledUsage", []string{"hcu_cu_sampled_usage", "hcu_cu_util"}},
		{"HCUWaveSampledUsage", []string{"hcu_wave_sampled_usage", "hcu_wave_util"}},
	}
	var groups []Group
	for _, device := range devices {
		for _, spec := range specs {
			var selected []string
			for _, metric := range spec.metrics {
				if _, ok := on[metric]; ok {
					selected = append(selected, metric)
				}
			}
			if len(selected) == 0 {
				continue
			}
			groups = append(groups, Group{Device: device, API: spec.api, Metrics: selected})
		}
	}
	return groups
}

// Run executes groups on one pool of at most workers goroutines.
// Each group writes only its own result slot. The returned map is merged
// after every worker has finished.
func Run(groups []Group, workers int) map[int]map[string]float64 {
	values := make([]map[string]float64, len(groups))
	if len(groups) == 0 {
		return map[int]map[string]float64{}
	}
	if workers < 1 {
		workers = 1
	}
	if workers > len(groups) {
		workers = len(groups)
	}
	jobs := make(chan int)
	var wg sync.WaitGroup
	for n := 0; n < workers; n++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				group := groups[i]
				if group.Run == nil {
					values[i] = map[string]float64{}
					continue
				}
				values[i] = group.Run()
			}
		}()
	}
	for i := range groups {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	merged := make(map[int]map[string]float64)
	for i, group := range groups {
		if merged[group.Device] == nil {
			merged[group.Device] = make(map[string]float64)
		}
		for metric, value := range values[i] {
			merged[group.Device][metric] = value
		}
	}
	return merged
}
