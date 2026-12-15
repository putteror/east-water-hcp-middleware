package config

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all application configuration grouped by domain
type Config struct {
	App        AppConfig
	ThirdParty ThirdPartyConfig
	Auth       AuthConfig
}

// AppConfig holds HTTP server configuration
type AppConfig struct {
	Name string
	Env  string
	Port string
}

// ThirdPartyConfig holds credentials and endpoints for external 3rd party APIs
type ThirdPartyConfig struct {
	BaseURL    string
	APIKey     string
	Secret     string
	Timeout    time.Duration
	Debug      bool
	UseMock    bool
	ConfigFile string
}

// RuntimeThirdPartyFile represents the JSON structure stored in config.json
type RuntimeThirdPartyFile struct {
	BaseURL        string `json:"baseUrl"`
	APIKey         string `json:"apiKey"`
	Secret         string `json:"secret"`
	TimeoutSeconds int    `json:"timeoutSeconds"`
	Debug          bool   `json:"debug"`
	UseMock        bool   `json:"useMock"`
}

// AuthConfig holds API key or authentication configuration for clients calling this backend
type AuthConfig struct {
	APIKey string
}

// LoadConfig loads environment variables and returns Config struct.
// ALL os.Getenv calls are strictly isolated in this file.
func LoadConfig() *Config {
	// Load .env from current working directory or alongside the executable
	loadDotEnv()

	appPort := getEnvWithDefault("PORT", "8080")
	appEnv := getEnvWithDefault("APP_ENV", "development")
	appName := getEnvWithDefault("APP_NAME", "eastwater-backend")

	// Third Party API configuration
	thirdPartyBaseURL := getEnvWithDefault("THIRD_PARTY_BASE_URL", "https://api.thirdparty.example.com")
	thirdPartyAPIKey := os.Getenv("THIRD_PARTY_API_KEY")
	thirdPartySecret := os.Getenv("THIRD_PARTY_SECRET")

	timeoutSecStr := getEnvWithDefault("THIRD_PARTY_TIMEOUT_SECONDS", "30")
	timeoutSec, err := strconv.Atoi(timeoutSecStr)
	if err != nil {
		timeoutSec = 30
	}

	debugStr := getEnvWithDefault("THIRD_PARTY_DEBUG", "false")
	debug := debugStr == "true" || debugStr == "1"

	useMockStr := getEnvWithDefault("USE_MOCK_3RDPARTY", "false")
	useMock := useMockStr == "true" || useMockStr == "1" || thirdPartyBaseURL == "mock"

	// Auth configuration
	authAPIKey := os.Getenv("API_KEY")

	cfg := &Config{
		App: AppConfig{
			Name: appName,
			Env:  appEnv,
			Port: appPort,
		},
		ThirdParty: ThirdPartyConfig{
			BaseURL:    thirdPartyBaseURL,
			APIKey:     thirdPartyAPIKey,
			Secret:     thirdPartySecret,
			Timeout:    time.Duration(timeoutSec) * time.Second,
			Debug:      debug,
			UseMock:    useMock,
			ConfigFile: ResolveConfigJSONPath(),
		},
		Auth: AuthConfig{
			APIKey: authAPIKey,
		},
	}

	if loaded, modErr := LoadThirdPartyFromJSON(cfg.ThirdParty.ConfigFile); modErr == nil && loaded != nil {
		loaded.ConfigFile = cfg.ThirdParty.ConfigFile
		cfg.ThirdParty = *loaded
		log.Printf("[Config] Loaded ThirdParty config from %s (BaseURL=%s)", cfg.ThirdParty.ConfigFile, cfg.ThirdParty.BaseURL)
	}

	return cfg
}

// ResolveConfigJSONPath locates config.json in current working directory or next to the executable.
func ResolveConfigJSONPath() string {
	const fileName = "config.json"
	if _, err := os.Stat(fileName); err == nil {
		abs, _ := filepath.Abs(fileName)
		if abs != "" {
			return abs
		}
		return fileName
	}
	if exePath, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exePath)
		candidate := filepath.Join(exeDir, fileName)
		if _, statErr := os.Stat(candidate); statErr == nil {
			return candidate
		}
		// If running a compiled binary outside source tree (not go-build temp), default next to executable
		if !strings.Contains(exeDir, "go-build") && !strings.Contains(exeDir, "/T/") {
			return candidate
		}
	}
	abs, _ := filepath.Abs(fileName)
	if abs != "" {
		return abs
	}
	return fileName
}

// LoadThirdPartyFromJSON reads ThirdPartyConfig from a config.json file.
func LoadThirdPartyFromJSON(path string) (*ThirdPartyConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var raw RuntimeThirdPartyFile
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	timeoutSec := raw.TimeoutSeconds
	if timeoutSec <= 0 {
		timeoutSec = 30
	}
	baseURL := strings.TrimSpace(raw.BaseURL)
	if baseURL == "" {
		baseURL = "https://api.thirdparty.example.com"
	}
	return &ThirdPartyConfig{
		BaseURL:    baseURL,
		APIKey:     strings.TrimSpace(raw.APIKey),
		Secret:     strings.TrimSpace(raw.Secret),
		Timeout:    time.Duration(timeoutSec) * time.Second,
		Debug:      raw.Debug,
		UseMock:    raw.UseMock || baseURL == "mock",
		ConfigFile: path,
	}, nil
}

// SaveThirdPartyToJSON persists ThirdPartyConfig to config.json cleanly.
func SaveThirdPartyToJSON(path string, cfg ThirdPartyConfig) error {
	if path == "" {
		path = ResolveConfigJSONPath()
	}
	timeoutSec := int(cfg.Timeout.Seconds())
	if timeoutSec <= 0 {
		timeoutSec = 30
	}
	payload := RuntimeThirdPartyFile{
		BaseURL:        strings.TrimSpace(cfg.BaseURL),
		APIKey:         strings.TrimSpace(cfg.APIKey),
		Secret:         strings.TrimSpace(cfg.Secret),
		TimeoutSeconds: timeoutSec,
		Debug:          cfg.Debug,
		UseMock:        cfg.UseMock,
	}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0644)
}

// EnsureConfigJSONFile creates config.json if it does not exist yet.
func EnsureConfigJSONFile(cfg ThirdPartyConfig) {
	path := cfg.ConfigFile
	if path == "" {
		path = ResolveConfigJSONPath()
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		if err := SaveThirdPartyToJSON(path, cfg); err == nil {
			log.Printf("[Config] Created initial %s from environment settings", path)
		}
	}
}

func loadDotEnv() {
	if err := godotenv.Load(); err == nil {
		return
	}

	if exePath, err := os.Executable(); err == nil {
		exeEnv := filepath.Join(filepath.Dir(exePath), ".env")
		if err := godotenv.Load(exeEnv); err == nil {
			log.Printf("[Config] Loaded .env from executable directory: %s", exeEnv)
			return
		}
	}

	log.Println("[Config] Notice: .env file not found, using system environment variables")
}

func getEnvWithDefault(key, defaultValue string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultValue
}
