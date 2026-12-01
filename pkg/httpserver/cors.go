package httpserver

import (
	"fmt"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/farhapartex/utube/pkg/config"
)

func newCORS(cfg config.CORS) (gin.HandlerFunc, error) {
	c := cors.Config{
		AllowMethods:     cfg.AllowedMethods,
		AllowHeaders:     cfg.AllowedHeaders,
		ExposeHeaders:    cfg.ExposedHeaders,
		AllowCredentials: cfg.AllowCredentials,
		MaxAge:           cfg.MaxAge,
	}

	if cfg.AllowsAnyOrigin() {
		c.AllowAllOrigins = true
	} else {
		c.AllowOrigins = cfg.AllowedOrigins
	}

	// cors.New panics on invalid settings, so validate first and fail startup with an error instead.
	if err := c.Validate(); err != nil {
		return nil, fmt.Errorf("cors: %w", err)
	}

	return cors.New(c), nil
}
