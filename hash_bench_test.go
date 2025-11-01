package main

import (
	"fmt"
	"io"
	"testing"
	"unsafe"

	"github.com/cespare/xxhash/v2"
)

var (
	shortStr  = `__name__="up",job="api"`
	mediumStr = `__name__="http_requests_total",job="frontend",instance="10.1.2.3:8080",status="500"`
	longStr   = `container_cpu_usage_seconds_total{namespace="prod",pod="api-6d8f9",container="app"}`
	xlongStr  = `kube_pod_info{namespace="prod",pod="api-6d8f9",node="node-1234",container="sidecar",version="v1.2.3",env="staging",region="us-west-2"}`
	short     = fmt.Sprintf("short_%d", len(shortStr))
	medium    = fmt.Sprintf("medium_%d", len(mediumStr))
	long      = fmt.Sprintf("long_%d", len(longStr))
	xlong     = fmt.Sprintf("xlong_%d", len(xlongStr))
)

var testStrings = []struct {
	name string
	data string
}{
	{short, shortStr},
	{medium, mediumStr},
	{long, longStr},
	{xlong, xlongStr},
}

// ---------- Implementations ----------

// 1️⃣ Unsafe (fast but not deterministic)
func yoloBytes(s string) []byte {
	return unsafe.Slice(unsafe.StringData(s), len(s))
}
func UnsafeHash(s string) uint64 {
	return xxhash.Sum64(yoloBytes(s))
}

// 2️⃣ Safe ([]byte conversion)
func SafeHash(s string) uint64 {
	return xxhash.Sum64([]byte(s))
}

// 3️⃣ Streaming (deterministic)
func ReuseStreamHash(h *xxhash.Digest, s string) uint64 {
	h.Reset()
	io.WriteString(h, s)
	return h.Sum64()
}
func PerCallStreamHash(s string) uint64 {
	h := xxhash.New()
	io.WriteString(h, s)
	return h.Sum64()
}

// ---------- Benchmarks ----------

// --- Reuse same hasher (serial) ---
func BenchmarkReuseStreamHash(b *testing.B) {
	h := xxhash.New()
	for _, ts := range testStrings {
		b.Run(ts.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				ReuseStreamHash(h, ts.data)
			}
		})
	}
}

// --- Reuse same hasher (parallel, one per goroutine) ---
func BenchmarkReuseStreamHashParallel(b *testing.B) {
	for _, ts := range testStrings {
		b.Run(ts.name, func(b *testing.B) {
			b.RunParallel(func(pb *testing.PB) {
				h := xxhash.New()
				for pb.Next() {
					ReuseStreamHash(h, ts.data)
				}
			})
		})
	}
}

// --- Create new hasher per call (serial) ---
func BenchmarkPerCallStreamHash(b *testing.B) {
	for _, ts := range testStrings {
		b.Run(ts.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				PerCallStreamHash(ts.data)
			}
		})
	}
}

// --- Create new hasher per call (parallel) ---
func BenchmarkPerCallStreamHashParallel(b *testing.B) {
	for _, ts := range testStrings {
		b.Run(ts.name, func(b *testing.B) {
			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					PerCallStreamHash(ts.data)
				}
			})
		})
	}
}

// --- Unsafe hash (serial) ---
func BenchmarkUnsafeHash(b *testing.B) {
	for _, ts := range testStrings {
		b.Run(ts.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				UnsafeHash(ts.data)
			}
		})
	}
}

// --- Unsafe hash (parallel) ---
func BenchmarkUnsafeHashParallel(b *testing.B) {
	for _, ts := range testStrings {
		b.Run(ts.name, func(b *testing.B) {
			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					UnsafeHash(ts.data)
				}
			})
		})
	}
}

// --- Safe hash (serial) ---
func BenchmarkSafeHash(b *testing.B) {
	for _, ts := range testStrings {
		b.Run(ts.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				SafeHash(ts.data)
			}
		})
	}
}

// --- Safe hash (parallel) ---
func BenchmarkSafeHashParallel(b *testing.B) {
	for _, ts := range testStrings {
		b.Run(ts.name, func(b *testing.B) {
			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					SafeHash(ts.data)
				}
			})
		})
	}
}
