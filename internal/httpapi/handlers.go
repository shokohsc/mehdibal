package httpapi

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"gasmeup-fr/internal/fuel"
	"gasmeup-fr/internal/station"
)

const sourceName = "Prix des carburants — DGCCRF"
const sourceURL = "https://www.prix-carburants.gouv.fr/rubrique/opendata/"
const sourceLicense = "Licence Ouverte 2.0"

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleReady(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := timeoutContext(r, 3*time.Second)
	defer cancel()

	if err := s.store.Ping(ctx); err != nil {
		s.logger.Error("readiness check failed", "error", err)
		writeError(w, http.StatusServiceUnavailable, "database_unavailable", "La base de données est indisponible.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (s *Server) handleFuels(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Cache-Control", "public, max-age=3600")
	writeJSON(w, http.StatusOK, map[string]any{"fuels": fuel.All})
}

func (s *Server) handleMeta(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := timeoutContext(r, 5*time.Second)
	defer cancel()

	stats, err := s.store.Stats(ctx)
	if err != nil {
		s.logger.Error("load catalog stats", "error", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "Impossible de lire les statistiques du catalogue.")
		return
	}

	w.Header().Set("Cache-Control", "public, max-age=30")
	writeJSON(w, http.StatusOK, map[string]any{
		"station_count":    stats.StationCount,
		"price_updated_at": stats.PriceUpdatedAt,
		"last_sync":        stats.LastSync,
		"generated_at":     time.Now().UTC(),
		"source": map[string]string{
			"name":    sourceName,
			"url":     sourceURL,
			"license": sourceLicense,
		},
	})
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	lat, err := requiredFloat(r, "lat")
	if err != nil || !finite(lat) || lat < -90 || lat > 90 {
		writeError(w, http.StatusBadRequest, "invalid_lat", "Le paramètre « lat » doit être une latitude valide.")
		return
	}
	lon, err := requiredFloat(r, "lon")
	if err != nil || !finite(lon) || lon < -180 || lon > 180 {
		writeError(w, http.StatusBadRequest, "invalid_lon", "Le paramètre « lon » doit être une longitude valide.")
		return
	}

	radius := 15.0
	if raw := strings.TrimSpace(r.URL.Query().Get("radius")); raw != "" {
		radius, err = strconv.ParseFloat(raw, 64)
		if err != nil || !finite(radius) || radius < 1 || radius > 50 {
			writeError(w, http.StatusBadRequest, "invalid_radius", "Le rayon doit être compris entre 1 et 50 km.")
			return
		}
	}

	fuelCode := fuel.Normalize(r.URL.Query().Get("fuel"))
	if fuelCode == "" {
		fuelCode = "gazole"
	}
	if !fuel.Valid(fuelCode) {
		writeError(w, http.StatusBadRequest, "invalid_fuel", "Ce carburant n'est pas pris en charge.")
		return
	}

	limit := 120
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		limit, err = strconv.Atoi(raw)
		if err != nil || limit < 1 || limit > 500 {
			writeError(w, http.StatusBadRequest, "invalid_limit", "La limite doit être comprise entre 1 et 500.")
			return
		}
	}

	ctx, cancel := timeoutContext(r, s.requestTimeout)
	defer cancel()

	stations, err := s.store.Search(ctx, station.SearchInput{
		Lat:      lat,
		Lon:      lon,
		RadiusKM: radius,
		Fuel:     fuelCode,
		Limit:    limit,
	})
	if err != nil {
		s.logger.Error("search stations", "error", err, "lat", lat, "lon", lon, "fuel", fuelCode)
		writeError(w, http.StatusInternalServerError, "internal_error", "Impossible de charger les stations autour de cette position.")
		return
	}

	w.Header().Set("Cache-Control", "public, max-age=60")
	writeJSON(w, http.StatusOK, map[string]any{
		"center":       map[string]float64{"lat": lat, "lon": lon},
		"radius_km":    radius,
		"fuel":         fuelCode,
		"count":        len(stations),
		"stations":     stations,
		"generated_at": time.Now().UTC(),
	})
}

func (s *Server) handleStation(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid_id", "Identifiant de station invalide.")
		return
	}

	ctx, cancel := timeoutContext(r, s.requestTimeout)
	defer cancel()

	detail, err := s.store.Get(ctx, id)
	if err != nil {
		if errors.Is(err, station.ErrNotFound) {
			writeError(w, http.StatusNotFound, "station_not_found", "Cette station n'existe pas.")
			return
		}
		s.logger.Error("get station", "error", err, "station_id", id)
		writeError(w, http.StatusInternalServerError, "internal_error", "Impossible de charger cette station.")
		return
	}

	w.Header().Set("Cache-Control", "public, max-age=120")
	writeJSON(w, http.StatusOK, detail)
}

func finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func requiredFloat(r *http.Request, key string) (float64, error) {
	raw := strings.TrimSpace(r.URL.Query().Get(key))
	if raw == "" {
		return 0, errors.New("missing parameter")
	}
	return strconv.ParseFloat(raw, 64)
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	})
}
