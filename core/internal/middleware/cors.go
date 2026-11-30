package middleware

import (
	"fmt"
	"slices"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/farhapartex/utube/core/internal/config"
)

const wildcardOrigin = "*"

func CORS(cfg config.CORSConfig) (gin.HandlerFunc, error) {
	c := cors.Config{
		AllowMethods:     cfg.AllowedMethods,
		AllowHeaders:     cfg.AllowedHeaders,
		ExposeHeaders:    cfg.ExposedHeaders,
		AllowCredentials: cfg.AllowCredentials,
		MaxAge:           cfg.MaxAge,
	}

	if slices.Contains(cfg.AllowedOrigins, wildcardOrigin) {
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
