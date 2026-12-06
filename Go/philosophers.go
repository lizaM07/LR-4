package main

import (
	"fmt"
	"math/rand"
	"sync"
	"sync/atomic"
	"time"
)

type Wire struct {
	value atomic.Bool
}

func (w *Wire) Set(v bool) { w.value.Store(v) }
func (w *Wire) Get() bool  { return w.value.Load() }

type ForkState int

const (
	ForkPS ForkState = iota
	ForkPL
	ForkPR
)

type Fork struct {
	X1, X2, X3, X4 *Wire
	PlOut, PrOut   *Wire

	State ForkState
}

func NewFork() *Fork { return &Fork{State: ForkPS} }

func (f *Fork) Step() {
	switch f.State {
	case ForkPS:
		if f.X1.Get() {
			f.State = ForkPL
		} else if f.X2.Get() && f.X3.Get() {
			f.State = ForkPR
		}
	case ForkPL:
		if f.X2.Get() {
			f.State = ForkPS
		}
	case ForkPR:
		if f.X4.Get() {
			f.State = ForkPS
		}
	}
	f.PlOut.Set(f.State == ForkPL)
	f.PrOut.Set(f.State == ForkPR)
}

type ServantState int

const (
	ServantF1 ServantState = iota
	ServantF2
)

type Servant struct {
	X5, X6, PlIn        *Wire
	F2Out, F1Out, Y1Out *Wire

	State ServantState
}

func NewServant() *Servant { return &Servant{State: ServantF1} }

func (s *Servant) Step() {
	switch s.State {
	case ServantF1:
		if s.X5.Get() {
			s.State = ServantF2
		}
	case ServantF2:
		if s.PlIn.Get() && s.X6.Get() {
			s.State = ServantF1
			s.Y1Out.Set(true)
		}
	}
	s.F2Out.Set(s.State == ServantF2)
	s.F1Out.Set(s.State == ServantF1)
}

type Philosopher struct {
	ID   int
	X5   *Wire
	Y1In *Wire
	RNG  *rand.Rand
}

func (p *Philosopher) Run(stop *atomic.Bool) {
	for !stop.Load() {
		p.X5.Set(true)

		deadline := time.Now().Add(2 * time.Second)
		for !p.Y1In.Get() {
			if time.Now().After(deadline) {
				p.X5.Set(false)
				time.Sleep(time.Duration(50+p.RNG.Intn(150)) * time.Millisecond)
				break
			}
			time.Sleep(time.Millisecond)
		}

		if p.Y1In.Get() {
			time.Sleep(time.Duration(20+p.RNG.Intn(80)) * time.Millisecond)
			p.X5.Set(false)
			time.Sleep(time.Duration(10+p.RNG.Intn(100)) * time.Millisecond)
		}
	}
	p.X5.Set(false)
}

type PhilosopherFork struct {
	Fork    *Fork
	Servant *Servant
	Phil    *Philosopher

	F2, F1, Pl, Pr, X5Wire, Y1Wire Wire

	InX3, InX4 *Wire
	OutPr      *Wire
	OutF2      *Wire
	OutF1      *Wire
}

func NewPhilosopherFork(id int) *PhilosopherFork {
	pf := &PhilosopherFork{
		Fork:    NewFork(),
		Servant: NewServant(),
		Phil:    &Philosopher{ID: id, RNG: rand.New(rand.NewSource(time.Now().UnixNano() + int64(id)))},
	}
	return pf
}

func (pf *PhilosopherFork) BindExternal(x3, x4, prOut, f2o, f1o, x5in *Wire) {
	pf.InX3 = x3
	pf.InX4 = x4
	pf.OutPr = prOut
	pf.OutF2 = f2o
	pf.OutF1 = f1o

	pf.Phil.X5 = x5in
	pf.Phil.Y1In = &pf.Y1Wire
}

func (pf *PhilosopherFork) WireInternal() {
	pf.Fork.X1 = &pf.F2
	pf.Fork.X2 = &pf.F1
	pf.Fork.X3 = pf.InX3
	pf.Fork.X4 = pf.InX4
	pf.Fork.PlOut = &pf.Pl
	pf.Fork.PrOut = &pf.Pr

	pf.Servant.X5 = pf.Phil.X5
	pf.Servant.X6 = pf.InX4
	pf.Servant.PlIn = &pf.Pl
	pf.Servant.F2Out = &pf.F2
	pf.Servant.F1Out = &pf.F1
	pf.Servant.Y1Out = &pf.Y1Wire
}

func (pf *PhilosopherFork) Step() {
	pf.Fork.Step()
	pf.Servant.Step()
	if pf.OutPr != nil {
		pf.OutPr.Set(pf.Pr.Get())
	}
	if pf.OutF2 != nil {
		pf.OutF2.Set(pf.Servant.State == ServantF2)
	}
	if pf.OutF1 != nil {
		pf.OutF1.Set(pf.Servant.State == ServantF1)
	}
}

type DoorFilter struct {
	N      int
	active int
	mu     sync.Mutex
}

func NewDoorFilter(n int) *DoorFilter { return &DoorFilter{N: n} }

func (d *DoorFilter) TryEnter() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.active >= d.N-1 {
		return false
	}
	d.active++
	return true
}

func (d *DoorFilter) Leave() {
	d.mu.Lock()
	if d.active > 0 {
		d.active--
	}
	d.mu.Unlock()
}

type DinnerTable struct {
	N      int
	Blocks []*PhilosopherFork
	Pr     []Wire
	F2     []Wire
	F1     []Wire
	X5W    []Wire
	Y1W    []Wire
	Filter *DoorFilter
	Stop   atomic.Bool
	Wg     sync.WaitGroup
}

func NewDinnerTable() *DinnerTable {
	n := 5
	t := &DinnerTable{
		N:      n,
		Blocks: make([]*PhilosopherFork, n),
		Pr:     make([]Wire, n),
		F2:     make([]Wire, n),
		F1:     make([]Wire, n),
		X5W:    make([]Wire, n),
		Y1W:    make([]Wire, n),
		Filter: NewDoorFilter(n),
	}

	for i := 0; i < n; i++ {
		right := (i - 1 + n) % n

		pf := NewPhilosopherFork(i)
		pf.BindExternal(
			&t.F2[right],
			&t.F1[right],

			&t.Pr[i],
			&t.F2[i],
			&t.F1[i],
			&t.X5W[i],
		)
		pf.WireInternal()
		t.Blocks[i] = pf
	}
	return t
}

func (t *DinnerTable) Start() {
	t.Stop.Store(false)

	for i := 0; i < t.N; i++ {
		t.Wg.Add(1)
		go func(i int) {
			defer t.Wg.Done()
			t.Blocks[i].Phil.Run(&t.Stop)
		}(i)
	}

	t.Wg.Add(1)
	go func() {
		defer t.Wg.Done()
		for !t.Stop.Load() {
			for i := 0; i < t.N; i++ {
				if t.Filter.TryEnter() {
					t.Blocks[i].Step()
					t.Filter.Leave()
				} else {
					time.Sleep(200 * time.Microsecond)
				}
			}
			time.Sleep(100 * time.Microsecond)
		}
		for i := 0; i < t.N; i++ {
			t.Blocks[i].Step()
		}
	}()
}

func (t *DinnerTable) StopAll() {
	t.Stop.Store(true)
	t.Wg.Wait()
}

func main() {
	fmt.Println("Автоматная сеть: вилка(P) + слуга(F) + философ(D)")
	fmt.Println("Запуск на 5 секунд...")
	fmt.Println()

	t := NewDinnerTable()
	t.Start()
	time.Sleep(5 * time.Second)
	t.StopAll()

	fmt.Println("Демонстрация завершена.")
}
