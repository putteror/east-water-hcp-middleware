package http

import (
	"embed"
	"html/template"
	"io/fs"
	"net/http"

	"github.com/gin-gonic/gin"
)

//go:embed web/layout/*.html web/pages/*.html web/static/*
var webFS embed.FS

// RegisterUIRoutes registers the embedded modular Web UI routes and static assets
func RegisterUIRoutes(r *gin.Engine) {
	tmpl := template.Must(template.ParseFS(webFS, "web/layout/*.html", "web/pages/*.html"))

	renderUI := func(c *gin.Context) {
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.Status(http.StatusOK)
		_ = tmpl.ExecuteTemplate(c.Writer, "base.html", nil)
	}

	r.GET("/", renderUI)
	r.GET("/ui", renderUI)

	if staticSub, err := fs.Sub(webFS, "web/static"); err == nil {
		r.StaticFS("/web-static", http.FS(staticSub))
	}
}
