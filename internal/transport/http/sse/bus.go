package sse

import (
	"encoding/json"
)

type Bus struct { subs map[chan interface{}]struct{}; add chan chan interface{}; rm chan chan interface{}; pub chan interface{} }

func NewBus() *Bus {
	b := &Bus{subs: map[chan interface{}]struct{}{}, add: make(chan chan interface{}), rm: make(chan chan interface{}), pub: make(chan interface{}, 64)}
	go b.loop()
	return b
}

func (b *Bus) loop() {
	for {
		select {
		case c := <-b.add:
			b.subs[c] = struct{}{}
		case c := <-b.rm:
			delete(b.subs, c)
			close(c)
		case ev := <-b.pub:
			for c := range b.subs { select { case c <- ev: default: } }
		}
	}
}

func (b *Bus) Subscribe() chan interface{} { ch := make(chan interface{}, 8); b.add <- ch; return ch }
func (b *Bus) Unsubscribe(ch chan interface{}) { b.rm <- ch }
func (b *Bus) Publish(v interface{}) { b.pub <- v }

// Simple SSE client writer

type Client struct { w ResponseWriter; r *Request }

type ResponseWriter interface{ Write([]byte)(int,error); Flush() }
type Request interface{}

func NewClient(w interface{ Write([]byte)(int,error); Flush() }, r interface{}) *Client { return &Client{w: w, r: r.(*http.Request)} }

// Minimal JSON sender
func (c *Client) SendJSON(event string, v interface{}) error {
	b, err := json.Marshal(v)
	if err != nil { return err }
	if _, err := c.w.Write([]byte("event: "+event+"\n")); err != nil { return err }
	if _, err := c.w.Write([]byte("data: ")); err != nil { return err }
	if _, err := c.w.Write(b); err != nil { return err }
	if _, err := c.w.Write([]byte("\n\n")); err != nil { return err }
	c.w.Flush()
	return nil
}
