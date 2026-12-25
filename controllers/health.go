package controllers

import (
	"encoding/json"
	"log"
	"net/http"
)

func HealthGet(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		w.WriteHeader(http.StatusMethodNotAllowed)

		type errorResponse struct {
			Error string `json:"error"`
		}

		errorBody, err := json.Marshal(errorResponse{Error: "method not allowed"})
		if err != nil {
			log.Fatal(err)
		}

		w.Write(errorBody)
		return
	}

	type HealthCheck struct {
		Status string `json:"status"`
	}

	healthCheckResponse := HealthCheck{
		Status: "ok",
	}

	jsonData, err := json.Marshal(healthCheckResponse)
	if err != nil {
		log.Fatal(err)
	}

	w.Write(jsonData)
}
