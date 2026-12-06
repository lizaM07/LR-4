package main

import (
	"math/rand"
	"sync"
)

// AsciiGenerator — потокобезопасный генератор ASCII.
// В Go rand.Rand НЕ потокобезопасен, поэтому либо используем глобальный
// rand.Intn (он потокобезопасен, но медленнее из-за мьютекса), либо
// sync.Pool с отдельным rand.Rand на каждый поток/горутину.
type AsciiGenerator struct{}

var (
	pool = sync.Pool{
		New: func() any {
			return rand.New(rand.NewSource(rand.Int63()))
		},
	}
)

const (
	minAscii = 32
	maxAscii = 126
)

// Next возвращает случайный печатный ASCII-символ.
func (AsciiGenerator) Next() byte {
	r := pool.Get().(*rand.Rand)
	defer pool.Put(r)
	return byte(minAscii + r.Intn(maxAscii-minAscii+1))
}
