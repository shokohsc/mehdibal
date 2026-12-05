package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultDatasetURL = "https://data.economie.gouv.fr/api/explore/v2.1/catalog/datasets/prix-des-carburants-en-france-flux-instantane-v2/exports/json"

	// Only request the fields we persist. This keeps the export around 20 MB.
	datasetSelect = "id,latitude,longitude,cp,pop,adresse,ville,horaires,services," +
		"departement,region,geom,gazole_prix,gazole_maj,sp95_prix,sp95_maj," +
		"sp98_prix,sp98_maj,e10_prix,e10_maj,e85_prix,e85_maj,gplc_prix,gplc_maj," +
		"horaires_automate_24_24"
)

// Config contains every runtime setting of the server.
type Config struct {
	Addr            string
	DatabaseURL     string
	SourceURL       string
	WebDir          string
	SyncInterval    time.Duration
	SyncOnStart     bool
	SyncBatchSize   int
	RequestTimeout  time.Duration
	ShutdownTimeout time.Duration
	AllowedOrigins  []string
}

// Load reads the configuration from the environment.
func Load() (Config, error) {
	cfg := Config{
		Addr:            env("ADDR", ":8080"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		SourceURL:       env("SOURCE_URL", defaultSourceURL()),
		WebDir:          env("WEB_DIR", "web/dist"),
		SyncInterval:    envDuration("SYNC_INTERVAL", 15*time.Minute),
		SyncOnStart:     envBool("SYNC_ON_START", true),
		SyncBatchSize:   envInt("SYNC_BATCH_SIZE", 400),
		RequestTimeout:  envDuration("REQUEST_TIMEOUT", 20*time.Second),
		ShutdownTimeout: envDuration("SHUTDOWN_TIMEOUT", 15*time.Second),
		AllowedOrigins:  envList("ALLOWED_ORIGINS", "http://localhost:5173"),
	}

	if strings.TrimSpace(cfg.DatabaseURL) == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	if cfg.SyncInterval <= 0 {
		return Config{}, fmt.Errorf("SYNC_INTERVAL must be positive")
	}
	if cfg.SyncBatchSize < 1 || cfg.SyncBatchSize > 5000 {
		return Config{}, fmt.Errorf("SYNC_BATCH_SIZE must be between 1 and 5000")
	}
	if cfg.RequestTimeout <= 0 {
		return Config{}, fmt.Errorf("REQUEST_TIMEOUT must be positive")
	}

	return cfg, nil
}

func defaultSourceURL() string {
	u, err := url.Parse(defaultDatasetURL)
	if err != nil {
		return defaultDatasetURL
	}
	q := u.Query()
	q.Set("select", datasetSelect)
	u.RawQuery = q.Encode()
	return u.String()
}

func env(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	v, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(v) == "" {
		return fallback
	}
	b, err := strconv.ParseBool(strings.TrimSpace(v))
	if err != nil {
		return fallback
	}
	return b
}

func envInt(key string, fallback int) int {
	v, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(v) == "" {
		return fallback
	}
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil {
		return fallback
	}
	return n
}

func envDuration(key string, fallback time.Duration) time.Duration {
	v, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(v) == "" {
		return fallback
	}
	d, err := time.ParseDuration(strings.TrimSpace(v))
	if err != nil {
		return fallback
	}
	return d
}

func envList(key, fallback string) []string {
	raw := env(key, fallback)
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
