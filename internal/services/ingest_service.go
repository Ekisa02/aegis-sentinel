package services

import (
	"context"
	"encoding/json"
	"time"

	"github.com/your-org/aegis-sentinel/internal/models"
	"github.com/your-org/aegis-sentinel/internal/repository"
	"github.com/your-org/aegis-sentinel/internal/transport/http/sse"
	"go.uber.org/zap"
)

type IngestService struct {
	Events repository.EventRepository
	Alerts repository.AlertRepository
	Det   Detector
	Log   *zap.Logger
	Bus   *sse.Bus
}

func NewIngestService(events repository.EventRepository, alerts repository.AlertRepository, det Detector, lg *zap.Logger) *IngestService {
	return &IngestService{Events: events, Alerts: alerts, Det: det, Log: lg, Bus: sse.NewBus()}
}

type IngestResult struct {
	Saved   int
	Alerts  int
	Latency time.Duration
}

func (s *IngestService) Ingest(ctx context.Context, evs []*models.NetworkEvent) (*IngestResult, error) {
	start := time.Now()
	saved := 0
	alerts := 0
	for _, e := range evs {
		if e.Timestamp.IsZero() {
			e.Timestamp = time.Now().UTC()
		}
		features := ToFeatures(e)
		score, parts := s.Det.Score(features)
		e.Score = score
		threshold := s.Det.Threshold()
		e.IsAnomalous = score >= threshold
		if err := s.Events.Create(ctx, e); err != nil {
			return nil, err
		}
		saved++
		if e.IsAnomalous {
			lvl, summary := AlertLevel(score, threshold)
			payload, _ := json.Marshal(parts)
			al := &models.Alert{EventID: e.ID, Score: score, Level: lvl, Summary: summary, Details: string(payload), Status: "open"}
			if err := s.Alerts.Create(ctx, al); err != nil {
				return nil, err
			}
			alerts++
			// Notify SSE subscribers
			s.Bus.Publish(*al)
		}
	}
	return &IngestResult{Saved: saved, Alerts: alerts, Latency: time.Since(start)}, nil
}
