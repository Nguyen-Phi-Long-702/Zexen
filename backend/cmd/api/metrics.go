package main

import (
	"log/slog"
	"os"
	"runtime"
	"runtime/metrics"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

var sampledAt atomic.Int64

func observe(route string, elapsed time.Duration) {
	// Giới hạn chi phí chụp bộ nhớ khi có nhiều probe đồng thời.
	now := time.Now().Unix()
	last := sampledAt.Load()
	if now-last < 60 || !sampledAt.CompareAndSwap(last, now) {
		return
	}
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	samples := []metrics.Sample{{Name: "/sched/latencies:seconds"}}
	metrics.Read(samples)
	h := samples[0].Value.Float64Histogram()
	var count, seen uint64
	for _, n := range h.Counts {
		count += n
	}
	var upper float64
	for i, n := range h.Counts {
		seen += n
		if seen*100 >= 95*count {
			upper = h.Buckets[i+1]
			break
		}
	}
	slog.Info("runtime", "route", route, "http_us", elapsed.Microseconds(),
		"rss_bytes", rss(), "HeapAlloc", m.HeapAlloc, "HeapInuse", m.HeapInuse,
		"StackInuse", m.StackInuse, "NumGC", m.NumGC, "PauseTotalNs", m.PauseTotalNs,
		"goroutines", runtime.NumGoroutine(), "sched_samples", count, "sched_p95_upper_s", upper)
}

func rss() int64 {
	data, err := os.ReadFile("/proc/self/statm")
	fields := strings.Fields(string(data))
	if err != nil || len(fields) < 2 {
		return -1
	}
	pages, err := strconv.ParseInt(fields[1], 10, 64)
	if err != nil {
		return -1
	}
	return pages * int64(os.Getpagesize())
}
