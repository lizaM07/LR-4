package main

import "time"

// Stopwatch — простой таймер.
// В Go нет RAII, поэтому start/stop вызываются явно.
type Stopwatch struct {
	t0      time.Time
	t1      time.Time
	running bool
}

func (s *Stopwatch) Start() {
	s.t0 = time.Now()
	s.running = true
}

func (s *Stopwatch) Stop() {
	s.t1 = time.Now()
	s.running = false
}

// Ms возвращает время в миллисекундах.
func (s *Stopwatch) Ms() float64 {
	var end time.Time
	if s.running {
		end = time.Now()
	} else {
		end = s.t1
	}
	return float64(end.Sub(s.t0).Nanoseconds()) / 1e6
}
