package http

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"eastwater-backend/internal/adapter/hikcentral"
	"eastwater-backend/internal/config"
	"eastwater-backend/internal/core/service"
	"eastwater-backend/internal/interface/http/handler"
)

func TestRouter_SwaggerAndHealth(t *testing.T) {
	cfg := &config.Config{
		App: config.AppConfig{
			Env:  "test",
			Port: "8080",
		},
		Auth: config.AuthConfig{
			APIKey: "test_key",
		},
	}

	hikCentralAdapter := hikcentral.NewMockAdapter()
	personSvc := service.NewPersonService(hikCentralAdapter)

	personHdl := handler.NewPersonHandler(personSvc)
	healthHdl := handler.NewHealthHandler(hikCentralAdapter)

	r := NewRouter(RouterDeps{
		Config:        cfg,
		PersonHandler: personHdl,
		HealthHandler: healthHdl,
	})

	t.Run("Swagger UI redirects or serves index.html", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/swagger/index.html", nil)
		req.RequestURI = "/swagger/index.html"
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected status 200 for swagger index, got %d", w.Code)
		}
	})

	t.Run("Embedded Web UI is served at / and /ui", func(t *testing.T) {
		for _, path := range []string{"/", "/ui"} {
			w := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodGet, path, nil)
			r.ServeHTTP(w, req)

			if w.Code != http.StatusOK {
				t.Fatalf("expected status 200 for %s, got %d", path, w.Code)
			}
			if !strings.Contains(w.Body.String(), "CENT ACCESS") {
				t.Errorf("expected HTML body to contain 'CENT ACCESS' for %s", path)
			}
		}
	})
}
