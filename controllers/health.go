package controllers

import (
	"encoding/json"
	"net/http"
)

func HealthGet(w http.ResponseWriter, req *http.Request) {
	// Return 405 for unsupported methods
	if req.Method != "GET" {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	type HealthCheck struct {
		Status string `json:"status"`
	}

	healthCheckResponse := HealthCheck{
		Status: "ok",
	}

	w.Header().Set("Content-Type", "application/json")
	jsonData, err := json.Marshal(healthCheckResponse)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Write(jsonData)
}