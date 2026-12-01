// Package docs holds the swaggo-generated spec (docs.go, swagger.json,
// swagger.yaml — regenerate with `pnpm docs:api`, never hand-edit) and serves
// it with a Scalar UI.
package docs

import (
	_ "embed"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"tiny-habit-club/api/infrastructure/config"
)

//go:embed scalar.html
var scalarTemplate string

//go:embed swagger.json
var swaggerJSON []byte

// Register mounts the docs UI at cfg.DocsPath and the spec at
// cfg.DocsPath + "/swagger.json". An empty DocsPath disables docs.
func Register(r *gin.Engine, cfg *config.Config) {
	if cfg.DocsPath == "" {
		return
	}
	specURL := cfg.DocsPath + "/swagger.json"
	page := strings.ReplaceAll(scalarTemplate, "{{SPEC_URL}}", specURL)
	r.GET(cfg.DocsPath, func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(page))
	})
	r.GET(specURL, func(c *gin.Context) {
		c.Data(http.StatusOK, "application/json", swaggerJSON)
	})
}
