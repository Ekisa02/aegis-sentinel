package http

import (
	"github.com/gin-gonic/gin"
	"github.com/your-org/aegis-sentinel/internal/config"
	"github.com/your-org/aegis-sentinel/internal/repository"
	"github.com/your-org/aegis-sentinel/internal/services"
	"go.uber.org/zap"
)

func NewRouter(cfg *config.Config, svc *services.IngestService, events repository.EventRepository, alerts repository.AlertRepository, lg *zap.Logger) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(CORS(cfg))

	h := &Handler{Cfg: &ConfigAdapter{ApiKeys: cfg.APIKeys}, Svc: svc, Events: events, Alerts: alerts, Log: lg}

	api := r.Group("/api/v1")
	api.Use(ApiKeyAuth(cfg.APIKeys))
	{
		api.POST("/events", h.PostEvents)
		api.GET("/events", h.GetEvents)
		api.GET("/alerts", h.GetAlerts)
		api.PATCH("/alerts/:id", h.PatchAlert)
		api.GET("/stream/alerts", h.StreamAlerts)
	}
	return r
}
