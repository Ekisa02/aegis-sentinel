package sse

import (
	"encoding/json"
	"net/http"
)

type Client struct{ w http.ResponseWriter; r *http.Request }

func NewClient(w http.ResponseWriter, r *http.Request) *Client { return &Client{w: w, r: r} }

func (c *Client) SendJSON(event string, v interface{}) error {
	b, err := json.Marshal(v)
	if err != nil { return err }
	if _, err := c.w.Write([]byte("event: "+event+"\n")); err != nil { return err }
	if _, err := c.w.Write([]byte("data: ")); err != nil { return err }
	if _, err := c.w.Write(b); err != nil { return err }
	if _, err := c.w.Write([]byte("\n\n")); err != nil { return err }
	if f, ok := c.w.(http.Flusher); ok { f.Flush() }
	return nil
}
