package handler

import (
	"context"
	"net/http"
	"strings"
	"time"

	"eastwater-backend/internal/adapter/hikcentral"
	"eastwater-backend/internal/config"
	"eastwater-backend/internal/core/common"
	"github.com/gin-gonic/gin"
)

// LiveConfigAdapter allows reading and updating HikCentral ThirdPartyConfig at runtime
type LiveConfigAdapter interface {
	GetConfig() config.ThirdPartyConfig
	UpdateConfig(cfg config.ThirdPartyConfig)
}

// SettingsPayload represents runtime HikCentral connection settings
type SettingsPayload struct {
	BaseURL        string `json:"baseUrl" binding:"required" example:"https://100.105.252.61:443"`
	APIKey         string `json:"apiKey" example:"45260141"`
	Secret         string `json:"secret" example:"B7st8igiJnEcu66AOqXX"`
	TimeoutSeconds int    `json:"timeoutSeconds" example:"30"`
	Debug          bool   `json:"debug" example:"true"`
	UseMock        bool   `json:"useMock" example:"false"`
	ConfigFile     string `json:"configFile,omitempty"`
}

// SettingsHandler handles GET/PUT/Test for runtime config.json settings
type SettingsHandler struct {
	cfg     *config.Config
	adapter LiveConfigAdapter
}

// NewSettingsHandler creates a new SettingsHandler
func NewSettingsHandler(cfg *config.Config, rawPort interface{}) *SettingsHandler {
	var liveAdapter LiveConfigAdapter
	if a, ok := rawPort.(LiveConfigAdapter); ok {
		liveAdapter = a
	}
	return &SettingsHandler{
		cfg:     cfg,
		adapter: liveAdapter,
	}
}

// GetSettings godoc
// @Summary      Get Runtime HikCentral Settings
// @Description  Read current HikCentral Pro connection settings from config.json
// @Tags         Settings
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {object}  common.APIResponse{data=SettingsPayload}
// @Router       /api/settings [get]
func (h *SettingsHandler) GetSettings(c *gin.Context) {
	current := h.cfg.ThirdParty
	if h.adapter != nil {
		current = h.adapter.GetConfig()
	}
	timeoutSec := int(current.Timeout.Seconds())
	if timeoutSec <= 0 {
		timeoutSec = 30
	}

	common.SuccessResponse(c, "Settings retrieved successfully", SettingsPayload{
		BaseURL:        current.BaseURL,
		APIKey:         current.APIKey,
		Secret:         current.Secret,
		TimeoutSeconds: timeoutSec,
		Debug:          current.Debug,
		UseMock:        current.UseMock,
		ConfigFile:     current.ConfigFile,
	})
}

// UpdateSettings godoc
// @Summary      Update Runtime HikCentral Settings
// @Description  Save HikCentral Pro connection settings to config.json and apply immediately without restart
// @Tags         Settings
// @Accept       json
// @Produce      json
// @Param        request  body      SettingsPayload  true  "Updated settings"
// @Security     ApiKeyAuth
// @Success      200      {object}  common.APIResponse{data=SettingsPayload}
// @Failure      400      {object}  common.APIResponse
// @Router       /api/settings [put]
func (h *SettingsHandler) UpdateSettings(c *gin.Context) {
	var req SettingsPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ErrorResponse(c, http.StatusBadRequest, "Invalid settings payload: "+err.Error())
		return
	}

	timeoutSec := req.TimeoutSeconds
	if timeoutSec <= 0 {
		timeoutSec = 30
	}

	configPath := h.cfg.ThirdParty.ConfigFile
	if configPath == "" {
		configPath = config.ResolveConfigJSONPath()
	}

	newCfg := config.ThirdPartyConfig{
		BaseURL:    strings.TrimSpace(req.BaseURL),
		APIKey:     strings.TrimSpace(req.APIKey),
		Secret:     strings.TrimSpace(req.Secret),
		Timeout:    time.Duration(timeoutSec) * time.Second,
		Debug:      req.Debug,
		UseMock:    req.UseMock || strings.TrimSpace(req.BaseURL) == "mock",
		ConfigFile: configPath,
	}

	if err := config.SaveThirdPartyToJSON(configPath, newCfg); err != nil {
		common.ErrorResponse(c, http.StatusInternalServerError, "Failed to save config.json: "+err.Error())
		return
	}

	h.cfg.ThirdParty = newCfg
	if h.adapter != nil {
		h.adapter.UpdateConfig(newCfg)
	}

	req.BaseURL = newCfg.BaseURL
	req.APIKey = newCfg.APIKey
	req.Secret = newCfg.Secret
	req.TimeoutSeconds = timeoutSec
	req.UseMock = newCfg.UseMock
	req.ConfigFile = configPath

	common.SuccessResponse(c, "Settings saved to config.json and applied immediately", req)
}

// TestSettings godoc
// @Summary      Test HikCentral Connection
// @Description  Test connection to HikCentral Pro using provided settings (or current saved settings)
// @Tags         Settings
// @Accept       json
// @Produce      json
// @Param        request  body      SettingsPayload  false  "Optional settings to test before saving"
// @Security     ApiKeyAuth
// @Success      200      {object}  common.APIResponse
// @Failure      502      {object}  common.APIResponse
// @Router       /api/settings/test [post]
func (h *SettingsHandler) TestSettings(c *gin.Context) {
	testCfg := h.cfg.ThirdParty
	if h.adapter != nil {
		testCfg = h.adapter.GetConfig()
	}

	var req SettingsPayload
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&req); err == nil && strings.TrimSpace(req.BaseURL) != "" {
			timeoutSec := req.TimeoutSeconds
			if timeoutSec <= 0 {
				timeoutSec = 10
			}
			testCfg = config.ThirdPartyConfig{
				BaseURL: strings.TrimSpace(req.BaseURL),
				APIKey:  strings.TrimSpace(req.APIKey),
				Secret:  strings.TrimSpace(req.Secret),
				Timeout: time.Duration(timeoutSec) * time.Second,
				Debug:   req.Debug,
			}
		}
	}

	if testCfg.UseMock || testCfg.BaseURL == "mock" {
		common.SuccessResponse(c, "Mock mode active (connection OK)", map[string]string{"baseUrl": testCfg.BaseURL})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	tempAdapter := hikcentral.NewAdapter(testCfg)
	if err := tempAdapter.CheckHealth(ctx); err != nil {
		common.ErrorResponse(c, http.StatusBadGateway, "HikCentral Pro connection failed: "+err.Error())
		return
	}

	common.SuccessResponse(c, "Connected to HikCentral Pro successfully", map[string]string{"baseUrl": testCfg.BaseURL})
}
