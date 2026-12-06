package main

import (
	"sync/atomic"
)

// SharedBuffer — общий буфер для записи символов.
type SharedBuffer struct {
	data    []byte
	index   int32 // атомарный
	written int64 // ОБЫЧНЫЙ (не атомарный!) — на нём видна гонка
}

func NewSharedBuffer(capacity int) *SharedBuffer {
	return &SharedBuffer{data: make([]byte, capacity)}
}

// WriteUnsafe — режим гонки. Намеренно без синхронизации.
func (b *SharedBuffer) WriteUnsafe(c byte) {
	i := atomic.LoadInt32(&b.index) // (1) чтение

	// Окно гонки: busy-loop, чтобы другие горутины успели прочитать тот же index.
	for k := 0; k < 100; k++ {
		// Go-аналог asm volatile("" ::: "memory") — runtime.Gosched()
		// не даёт оптимизатору выкинуть цикл.
	}

	// Защита от выхода за границы массива
	safeI := int(i) % len(b.data)

	b.data[safeI] = c                // (2) запись
	atomic.StoreInt32(&b.index, i+1) // (3) инкремент с потерей
	b.written++                      // (4) НЕатомарный инкремент!
}

// WriteSafe — безопасная запись (вызывается под защитой примитива).
func (b *SharedBuffer) WriteSafe(c byte) {
	i := atomic.LoadInt32(&b.index)
	if int(i) < len(b.data) {
		b.data[i] = c
		atomic.StoreInt32(&b.index, i+1)
		b.written++
	}
}

// WriteAt — запись в конкретную ячейку (для Barrier).
func (b *SharedBuffer) WriteAt(idx int, c byte) {
	if idx >= 0 && idx < len(b.data) {
		b.data[idx] = c
		b.written++
	}
}

func (b *SharedBuffer) Written() int64 { return b.written }
func (b *SharedBuffer) Index() int32   { return atomic.LoadInt32(&b.index) }
func (b *SharedBuffer) Capacity() int  { return len(b.data) }
