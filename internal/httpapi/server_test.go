package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func testHandler(t *testing.T) http.Handler {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewHandler(nil, logger, Options{
		WebDir:         t.TempDir(),
		RequestTimeout: time.Second,
	})
}

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	testHandler(t).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func TestSearchValidation(t *testing.T) {
	cases := []struct {
		name string
		url  string
		code string
	}{
		{"missing coordinates", "/api/v1/stations", "invalid_lat"},
		{"nan latitude", "/api/v1/stations?lat=NaN&lon=2", "invalid_lat"},
		{"infinite longitude", "/api/v1/stations?lat=48&lon=Inf", "invalid_lon"},
		{"out of range latitude", "/api/v1/stations?lat=91&lon=2", "invalid_lat"},
		{"nan radius", "/api/v1/stations?lat=48&lon=2&radius=NaN", "invalid_radius"},
		{"radius too large", "/api/v1/stations?lat=48&lon=2&radius=51", "invalid_radius"},
		{"unknown fuel", "/api/v1/stations?lat=48&lon=2&fuel=xyz", "invalid_fuel"},
		{"zero limit", "/api/v1/stations?lat=48&lon=2&limit=0", "invalid_limit"},
		{"limit too large", "/api/v1/stations?lat=48&lon=2&limit=501", "invalid_limit"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			testHandler(t).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.url, nil))

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", rec.Code)
			}
			var body struct {
				Error struct {
					Code string `json:"code"`
				} `json:"error"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode error body: %v", err)
			}
			if body.Error.Code != tc.code {
				t.Fatalf("error code = %q, want %q", body.Error.Code, tc.code)
			}
		})
	}
}

func TestUnknownAPIReturnsJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	testHandler(t).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/does-not-exist", nil))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("content type = %q", got)
	}
}

func TestSPAFallbackAndMissingBuild(t *testing.T) {
	dir := t.TempDir()

	missing := httptest.NewRecorder()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	NewHandler(nil, logger, Options{WebDir: dir, RequestTimeout: time.Second}).
		ServeHTTP(missing, httptest.NewRequest(http.MethodGet, "/", nil))
	if missing.Code != http.StatusServiceUnavailable {
		t.Fatalf("missing build status = %d, want 503", missing.Code)
	}

	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<!doctype html><title>app</title>"), 0o600); err != nil {
		t.Fatal(err)
	}

	rec := httptest.NewRecorder()
	NewHandler(nil, logger, Options{WebDir: dir, RequestTimeout: time.Second}).
		ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/stations/42", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("fallback status = %d, want 200", rec.Code)
	}
	if rec.Body.String() != "<!doctype html><title>app</title>" {
		t.Fatalf("unexpected fallback body: %q", rec.Body.String())
	}

	missingAsset := httptest.NewRecorder()
	NewHandler(nil, logger, Options{WebDir: dir, RequestTimeout: time.Second}).
		ServeHTTP(missingAsset, httptest.NewRequest(http.MethodGet, "/assets/missing.js", nil))
	if missingAsset.Code != http.StatusNotFound {
		t.Fatalf("missing asset status = %d, want 404", missingAsset.Code)
	}
}
