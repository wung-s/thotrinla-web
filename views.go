package main

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/wung-s/thotrinla-web/internal/obs"
)

// pageTrackingReq leaves out the deviceName the app also sends: people put their own name in it,
// so it must not reach the logs
type pageTrackingReq struct {
	DeviceManufacturer string `json:"deviceManufacturer"`
	DeviceModelName    string `json:"deviceModelName"`
}

// trackView logs that a screen of the app was opened
func trackView(logger *slog.Logger, view string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var payload pageTrackingReq
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			failRequest(w, r, "decode view payload", err)
			return
		}

		attrs := []slog.Attr{
			slog.String(obs.View, view),
			slog.String(obs.DeviceManufacturer, payload.DeviceManufacturer),
			slog.String(obs.DeviceModelName, payload.DeviceModelName),
		}
		if songID := chi.URLParam(r, "songID"); songID != "" {
			attrs = append(attrs, slog.String(obs.SongID, songID))
		}
		logger.LogAttrs(r.Context(), slog.LevelInfo, "page viewed", attrs...)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
	}
}
