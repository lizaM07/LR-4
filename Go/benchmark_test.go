package main

import (
	"sync"
	"testing"
)

const (
	benchThreads   = 8
	benchIteration = 50_000
)

// Вспомогательная функция НЕ должна начинаться с "Benchmark"
func runSyncBenchmark(b *testing.B, makeWriter func(*SharedBuffer) func(byte)) {
	bufCap := benchThreads*benchIteration + 1024

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf := NewSharedBuffer(bufCap)
		writer := makeWriter(buf)
		var wg2 sync.WaitGroup
		wg2.Add(benchThreads)
		for t := 0; t < benchThreads; t++ {
			go func() {
				defer wg2.Done()
				gen := AsciiGenerator{}
				for j := 0; j < benchIteration; j++ {
					writer(gen.Next())
				}
			}()
		}
		wg2.Wait()
	}
}

func BenchmarkMutex(b *testing.B) {
	runSyncBenchmark(b, func(buf *SharedBuffer) func(byte) {
		return NewMutexSync(buf).Write
	})
}

func BenchmarkSemaphore(b *testing.B) {
	runSyncBenchmark(b, func(buf *SharedBuffer) func(byte) {
		return NewSemaphoreSync(buf).Write
	})
}

func BenchmarkMonitor(b *testing.B) {
	runSyncBenchmark(b, func(buf *SharedBuffer) func(byte) {
		return NewMonitorSync(buf).Write
	})
}

func BenchmarkSpinLock(b *testing.B) {
	runSyncBenchmark(b, func(buf *SharedBuffer) func(byte) {
		return NewSpinLockSync(buf).Write
	})
}

func BenchmarkSpinWait(b *testing.B) {
	runSyncBenchmark(b, func(buf *SharedBuffer) func(byte) {
		return NewSpinWaitSync(buf).Write
	})
}

func BenchmarkRace(b *testing.B) {
	runSyncBenchmark(b, func(buf *SharedBuffer) func(byte) {
		return buf.WriteUnsafe
	})
}

func BenchmarkBarrier(b *testing.B) {
	bufCap := benchThreads*benchIteration + 1024
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf := NewSharedBuffer(bufCap)
		bar := NewBarrierSync(buf, benchThreads)
		var wg sync.WaitGroup
		wg.Add(benchThreads)
		for t := 0; t < benchThreads; t++ {
			go func(id int) {
				defer wg.Done()
				gen := AsciiGenerator{}
				for j := 0; j < benchIteration; j++ {
					bar.WritePhase(gen.Next(), id, j)
				}
			}(t)
		}
		wg.Wait()
	}
}
