package http

import (
	"net/http"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/your-org/aegis-sentinel/internal/config"
)

func ApiKeyAuth(keys []string) gin.HandlerFunc {
	set := map[string]struct{}{}
	for _, k := range keys { set[strings.TrimSpace(k)] = struct{}{} }
	return func(c *gin.Context) {
		key := c.GetHeader("X-API-Key")
		if _, ok := set[key]; !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing or invalid api key"})
			return
		}
		c.Next()
	}
}

func CORS(cfg *config.Config) gin.HandlerFunc {
	c := cors.DefaultConfig()
	if len(cfg.CORSAllowedOrigins) == 1 && cfg.CORSAllowedOrigins[0] == "*" {
		c.AllowAllOrigins = true
	} else {
		c.AllowOrigins = cfg.CORSAllowedOrigins
	}
	c.AddAllowHeaders("X-API-Key")
	return cors.New(c)
}
