package http

import (
	_ "embed"
	"net/http"

	"github.com/gin-gonic/gin"
)

//go:embed web/index.html
var uiIndexHTML string

// RegisterUIRoutes registers the embedded Web UI tester routes
func RegisterUIRoutes(r *gin.Engine) {
	handler := func(c *gin.Context) {
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.String(http.StatusOK, uiIndexHTML)
	}

	r.GET("/", handler)
	r.GET("/ui", handler)
}
