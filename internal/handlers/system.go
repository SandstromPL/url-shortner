package handlers

import (
	"context"
	"net/http"
	"time"

	"scaleurl/internal/cache"
	"scaleurl/internal/db"
)

const currentVersion = "v2"

type dependencyChecks struct {
	Database string `json:"database"`
	Redis    string `json:"redis"`
}

type statusResponse struct {
	Status  string           `json:"status"`
	Service string           `json:"service"`
	Version string           `json:"version"`
	Checks  dependencyChecks `json:"checks,omitempty"`
}

// Health reports whether the process is up.
func Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, statusResponse{
		Status:  "ok",
		Service: "scaleurl",
		Version: currentVersion,
	})
}

// Ready reports whether downstream dependencies are reachable.
func Ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	checks, ready := dependencyStatus(ctx)
	status := http.StatusOK
	state := "ready"
	if !ready {
		status = http.StatusServiceUnavailable
		state = "degraded"
	}

	writeJSON(w, status, statusResponse{
		Status:  state,
		Service: "scaleurl",
		Version: currentVersion,
		Checks:  checks,
	})
}

func dependencyStatus(ctx context.Context) (dependencyChecks, bool) {
	checks := dependencyChecks{
		Database: "not_connected",
		Redis:    "not_connected",
	}
	ready := true

	if db.Pool == nil {
		ready = false
	} else if err := db.Pool.Ping(ctx); err != nil {
		checks.Database = "unreachable"
		ready = false
	} else {
		checks.Database = "ok"
	}

	if cache.Client == nil {
		ready = false
	} else if err := cache.Client.Ping(ctx).Err(); err != nil {
		checks.Redis = "unreachable"
		ready = false
	} else {
		checks.Redis = "ok"
	}

	return checks, ready
}
