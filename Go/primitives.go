package main

import (
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

// ============ 1. MUTEX ============
type MutexSync struct {
	mu  sync.Mutex
	buf *SharedBuffer
}

func NewMutexSync(b *SharedBuffer) *MutexSync { return &MutexSync{buf: b} }

func (s *MutexSync) Write(c byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.buf.WriteSafe(c)
}

// ============ 2. SEMAPHORE ============
// В Go семафор эмулируется буферизованным каналом.
type SemaphoreSync struct {
	sem chan struct{}
	buf *SharedBuffer
}

func NewSemaphoreSync(b *SharedBuffer) *SemaphoreSync {
	sem := make(chan struct{}, 1)
	sem <- struct{}{} // начальный «токен»
	return &SemaphoreSync{sem: sem, buf: b}
}

func (s *SemaphoreSync) Write(c byte) {
	<-s.sem // acquire
	s.buf.WriteSafe(c)
	s.sem <- struct{}{} // release
}

// ============ 3. BARRIER ============
// В Go нет встроенного std::barrier. Реализуем через sync.Cond.
// sync.WaitGroup использовать в цикле нельзя (паника при повторном Wait).
type BarrierSync struct {
	n     int
	buf   *SharedBuffer
	mu    sync.Mutex
	count int
	gen   int // номер поколения (фазы)
	cond  *sync.Cond
}

func NewBarrierSync(b *SharedBuffer, participants int) *BarrierSync {
	s := &BarrierSync{n: participants, buf: b}
	s.cond = sync.NewCond(&s.mu)
	return s
}

func (s *BarrierSync) ArriveAndWait() {
	s.mu.Lock()
	defer s.mu.Unlock()

	gen := s.gen
	s.count++

	if s.count == s.n {
		// Последний пришёл — сбрасываем счётчик, открываем новую фазу.
		s.count = 0
		s.gen++
		s.cond.Broadcast()
	} else {
		// Ждём, пока поколение сменится (пока последний не придёт).
		for gen == s.gen {
			s.cond.Wait()
		}
	}
}

func (s *BarrierSync) WritePhase(c byte, threadId, iteration int) {
	slot := (threadId*1000 + iteration) % s.buf.Capacity()
	s.buf.WriteAt(slot, c)
	s.ArriveAndWait()
}

// ============ 4. SPINLOCK (TTAS) ============
type SpinLockSync struct {
	flag int32
	buf  *SharedBuffer
}

func NewSpinLockSync(b *SharedBuffer) *SpinLockSync { return &SpinLockSync{buf: b} }

func (s *SpinLockSync) Write(c byte) {
	// TTAS: сначала дешёвый load, потом дорогой CAS.
	for atomic.LoadInt32(&s.flag) != 0 {
		runtime.Gosched() // аналог PAUSE — уступаем планировщику
	}
	for !atomic.CompareAndSwapInt32(&s.flag, 0, 1) {
		for atomic.LoadInt32(&s.flag) != 0 {
			runtime.Gosched()
		}
	}
	s.buf.WriteSafe(c)
	atomic.StoreInt32(&s.flag, 0)
}

// ============ 5. SPINWAIT (адаптивное ожидание) ============
type SpinWaitSync struct {
	flag int32
	buf  *SharedBuffer
}

func NewSpinWaitSync(b *SharedBuffer) *SpinWaitSync { return &SpinWaitSync{buf: b} }

func (s *SpinWaitSync) Write(c byte) {
	spins := 0
	for !atomic.CompareAndSwapInt32(&s.flag, 0, 1) {
		spins++
		if spins < 10 {
			// чистый spin
		} else if spins < 20 {
			runtime.Gosched() // уступаем горутину
		} else {
			time.Sleep(50 * time.Microsecond)
		}
	}
	s.buf.WriteSafe(c)
	atomic.StoreInt32(&s.flag, 0)
}

// ============ 6. MONITOR ============
// В Go нет реентерабельного мьютекса. Ближайший аналог — sync.Mutex,
// обёрнутый в структуру с более «мониторным» API.
type MonitorSync struct {
	mu  sync.Mutex
	buf *SharedBuffer
}

func NewMonitorSync(b *SharedBuffer) *MonitorSync { return &MonitorSync{buf: b} }

func (s *MonitorSync) Write(c byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.buf.WriteSafe(c)
}
