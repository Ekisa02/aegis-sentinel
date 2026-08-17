package services

import (
	"fmt"

	"github.com/your-org/aegis-sentinel/internal/models"
	"github.com/your-org/aegis-sentinel/pkg/detector"
)

type Detector interface {
	Score(e detector.EventFeatures) (float64, map[string]float64)
	Threshold() float64
}

func ToFeatures(e *models.NetworkEvent) detector.EventFeatures {
	return detector.EventFeatures{
		SrcIP:    e.SrcIP,
		DstIP:    e.DstIP,
		SrcPort:  e.SrcPort,
		DstPort:  e.DstPort,
		Protocol: e.Protocol,
		BytesIn:  float64(e.BytesIn),
		BytesOut: float64(e.BytesOut),
		Packets:  float64(e.Packets),
		Duration: float64(e.DurationMs),
	}
}

func AlertLevel(score, threshold float64) (string, string) {
	if score >= threshold*1.8 {
		return "critical", fmt.Sprintf("score %.2f exceeds critical threshold", score)
	}
	if score >= threshold*1.2 {
		return "warn", fmt.Sprintf("score %.2f exceeds warning threshold", score)
	}
	return "info", fmt.Sprintf("score %.2f near threshold", score)
}
