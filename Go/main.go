package main

import (
	"fmt"
	"strings"
	"sync"
)

type Result struct {
	Written    int64
	FinalIndex int32
	Ms         float64
}

func RunExperiment(threads, iterations int,
	writer func(byte), buf *SharedBuffer) Result {

	sw := &Stopwatch{}
	var wg sync.WaitGroup
	wg.Add(threads)

	sw.Start()
	for t := 0; t < threads; t++ {
		go func() {
			defer wg.Done()
			gen := AsciiGenerator{}
			for i := 0; i < iterations; i++ {
				writer(gen.Next())
			}
		}()
	}
	wg.Wait()
	sw.Stop()

	return Result{buf.Written(), buf.Index(), sw.Ms()}
}

func PrintHeader() {
	fmt.Printf("%-12s %-9s %-12s %-12s %-9s %-12s\n",
		"Primitive", "Threads", "Written", "Expected", "Lost", "Time(ms)")
	fmt.Println(strings.Repeat("-", 66))
}

func PrintRow(name string, threads int, written, expected int64, ms float64) {
	fmt.Printf("%-12s %-9d %-12d %-12d %-9d %-12.3f\n",
		name, threads, written, expected, expected-written, ms)
}

func main() {
	threadCounts := []int{2, 4, 8, 16}
	iterations := 100_000

	PrintHeader()

	for _, T := range threadCounts {
		expected := int64(T) * int64(iterations)
		capacity := int(expected) + 1024

		// RACE
		{
			buf := NewSharedBuffer(capacity)
			r := RunExperiment(T, iterations, buf.WriteUnsafe, buf)
			PrintRow("RACE", T, r.Written, expected, r.Ms)
		}

		// Mutex
		{
			buf := NewSharedBuffer(capacity)
			m := NewMutexSync(buf)
			r := RunExperiment(T, iterations, m.Write, buf)
			PrintRow("Mutex", T, r.Written, expected, r.Ms)
		}

		// Semaphore
		{
			buf := NewSharedBuffer(capacity)
			sem := NewSemaphoreSync(buf)
			r := RunExperiment(T, iterations, sem.Write, buf)
			PrintRow("Semaphore", T, r.Written, expected, r.Ms)
		}

		// Monitor
		{
			buf := NewSharedBuffer(capacity)
			mon := NewMonitorSync(buf)
			r := RunExperiment(T, iterations, mon.Write, buf)
			PrintRow("Monitor", T, r.Written, expected, r.Ms)
		}

		// SpinLock
		{
			buf := NewSharedBuffer(capacity)
			sl := NewSpinLockSync(buf)
			r := RunExperiment(T, iterations, sl.Write, buf)
			PrintRow("SpinLock", T, r.Written, expected, r.Ms)
		}

		// SpinWait
		{
			buf := NewSharedBuffer(capacity)
			sw := NewSpinWaitSync(buf)
			r := RunExperiment(T, iterations, sw.Write, buf)
			PrintRow("SpinWait", T, r.Written, expected, r.Ms)
		}

		// Barrier
		{
			buf := NewSharedBuffer(capacity)
			bar := NewBarrierSync(buf, T)
			swTimer := &Stopwatch{}
			var wg sync.WaitGroup
			wg.Add(T)

			swTimer.Start()
			for t := 0; t < T; t++ {
				go func(id int) {
					defer wg.Done()
					gen := AsciiGenerator{}
					for i := 0; i < iterations; i++ {
						bar.WritePhase(gen.Next(), id, i)
					}
				}(t)
			}
			wg.Wait()
			swTimer.Stop()

			PrintRow("Barrier", T, buf.Written(), expected, swTimer.Ms())
		}

		fmt.Println(strings.Repeat("-", 66))
	}
}
