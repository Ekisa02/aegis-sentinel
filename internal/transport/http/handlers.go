package http

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/your-org/aegis-sentinel/internal/models"
	"github.com/your-org/aegis-sentinel/internal/repository"
	"github.com/your-org/aegis-sentinel/internal/services"
	"github.com/your-org/aegis-sentinel/internal/transport/http/sse"
	"go.uber.org/zap"
)

type Handler struct {
	Cfg     *ConfigAdapter
	Svc     *services.IngestService
	Events  repository.EventRepository
	Alerts  repository.AlertRepository
	Log     *zap.Logger
}

type ConfigAdapter struct{ ApiKeys []string }

type PostEventsRequest struct {
	Batch []*models.NetworkEvent `json:"batch"`
}

func (h *Handler) PostEvents(c *gin.Context) {
	var body interface{}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var events []*models.NetworkEvent
	switch v := body.(type) {
	case map[string]interface{}:
		// Could be a wrapper with batch or a single event
		if arr, ok := v["batch"]; ok {
			b, ok := arr.([]interface{})
			if !ok { c.JSON(http.StatusBadRequest, gin.H{"error":"invalid batch"}); return }
			for _, it := range b {
				m, ok := it.(map[string]interface{})
				if !ok { continue }
				e := mapToEvent(m)
				events = append(events, e)
			}
		} else {
			e := mapToEvent(v)
			events = append(events, e)
		}
	case []interface{}:
		for _, it := range v {
			m, ok := it.(map[string]interface{})
			if !ok { continue }
			e := mapToEvent(m)
			events = append(events, e)
		}
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error":"unsupported payload"})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	res, err := h.Svc.Ingest(ctx, events)
	if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	c.JSON(http.StatusOK, gin.H{"saved": res.Saved, "alerts": res.Alerts, "latency_ms": res.Latency.Milliseconds()})
}

func (h *Handler) GetEvents(c *gin.Context) {
	var an *bool
	if v := c.Query("anomalous"); v != "" {
		b := v == "true" || v == "1"
		an = &b
	}
	limit := 100
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil { limit = n }
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()
	items, err := h.Events.List(ctx, an, limit)
	if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	c.JSON(http.StatusOK, items)
}

func (h *Handler) GetAlerts(c *gin.Context) {
	status := c.Query("status")
	limit := 100
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil { limit = n }
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()
	items, err := h.Alerts.List(ctx, status, limit)
	if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	c.JSON(http.StatusOK, items)
}

func (h *Handler) PatchAlert(c *gin.Context) {
	id64, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil { c.JSON(http.StatusBadRequest, gin.H{"error":"invalid id"}); return }
	var body struct{ Status string `json:"status"` }
	if err := c.ShouldBindJSON(&body); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
	if body.Status != "open" && body.Status != "ack" && body.Status != "resolved" {
		c.JSON(http.StatusBadRequest, gin.H{"error":"invalid status"}); return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()
	if err := h.Alerts.UpdateStatus(ctx, uint(id64), body.Status); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) StreamAlerts(c *gin.Context) {
	client := sse.NewClient(c.Writer, c.Request)
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Writer.Flush()
	ch := h.Svc.Bus.Subscribe()
	defer h.Svc.Bus.Unsubscribe(ch)
	for {
		select {
		case <-c.Request.Context().Done():
			return
		case al := <-ch:
			_ = client.SendJSON("alert", al)
		}
	}
}

func mapToEvent(m map[string]interface{}) *models.NetworkEvent {
	e := &models.NetworkEvent{}
	// parse helpers
	getStr := func(k string) string { if v, ok := m[k]; ok { if s, ok := v.(string); ok { return s } }; return "" }
	getInt := func(k string) int { if v, ok := m[k]; ok { switch t := v.(type) { case float64: return int(t); case int: return t } }; return 0 }
	getI64 := func(k string) int64 { if v, ok := m[k]; ok { switch t := v.(type) { case float64: return int64(t); case int64: return t; case int: return int64(t) } }; return 0 }
	// assign
	if ts := getStr("timestamp"); ts != "" { if tt, err := time.Parse(time.RFC3339, ts); err == nil { e.Timestamp = tt } }
	e.SrcIP = getStr("src_ip")
	e.DstIP = getStr("dst_ip")
	e.Protocol = strings.ToLower(getStr("protocol"))
	e.SrcPort = getInt("src_port")
	e.DstPort = getInt("dst_port")
	e.BytesIn = getI64("bytes_in")
	e.BytesOut = getI64("bytes_out")
	e.Packets = getI64("packets")
	e.DurationMs = getI64("duration_ms")
	e.Flags = getStr("flags")
	return e
}
