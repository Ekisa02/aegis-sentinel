package sse

// bus_fix.go contains the Bus implementation with standard types.

import (
	"encoding/json"
)

type Bus struct {
	subs map[chan interface{}]struct{}
	add  chan chan interface{}
	rm   chan chan interface{}
	pub  chan interface{}
}

func NewBus() *Bus {
	b := &Bus{
		subs: map[chan interface{}]struct{}{},
		add:  make(chan chan interface{}),
		rm:   make(chan chan interface{}),
		pub:  make(chan interface{}, 64),
	}
	go b.loop()
	return b
}

func (b *Bus) loop() {
	for {
		select {
		case c := <-b.add:
			b.subs[c] = struct{}{}
		case c := <-b.rm:
			if _, ok := b.subs[c]; ok {
				delete(b.subs, c)
				close(c)
			}
		case ev := <-b.pub:
			for c := range b.subs {
				select { case c <- ev: default: }
			}
		}
	}
}

func (b *Bus) Subscribe() chan interface{} { ch := make(chan interface{}, 8); b.add <- ch; return ch }
func (b *Bus) Unsubscribe(ch chan interface{}) { b.rm <- ch }
func (b *Bus) Publish(v interface{}) { b.pub <- v }

// Dummy to avoid unused import in some builds
var _ = json.Marshal
