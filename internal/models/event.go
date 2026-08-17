package models

import (
	"time"
)

type NetworkEvent struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Timestamp  time.Time `json:"timestamp"`
	SrcIP      string    `json:"src_ip"`
	DstIP      string    `json:"dst_ip"`
	SrcPort    int       `json:"src_port"`
	DstPort    int       `json:"dst_port"`
	Protocol   string    `json:"protocol"`
	BytesIn    int64     `json:"bytes_in"`
	BytesOut   int64     `json:"bytes_out"`
	Packets    int64     `json:"packets"`
	DurationMs int64     `json:"duration_ms"`
	Flags      string    `json:"flags"`

	Score       float64 `json:"score"`
	IsAnomalous bool    `json:"is_anomalous"`
}

type Alert struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	EventID uint          `json:"event_id"`
	Event   *NetworkEvent `json:"event"`

	Score   float64 `json:"score"`
	Level   string  `json:"level"` // info|warn|critical
	Summary string  `json:"summary"`
	Details string  `json:"details"` // JSON string or free text
	Status  string  `json:"status"`  // open|ack|resolved
}
