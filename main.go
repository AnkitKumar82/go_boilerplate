package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/AnkitKumar82/go_boilerplate/controllers"
)

// normalizePort normalizes the port value to ensure it's in the correct format for http.Server.Addr
// It accepts both "8080" and ":8080" formats and returns ":8080" as default when empty.
// After removing an optional leading colon, the value must contain only numeric characters
// and be within the valid TCP port range (1-65535). Invalid input returns an empty string
// and a meaningful error.
func normalizePort(port string) (string, error) {
	if port == "" {
		return ":8080", nil
	}

	// Accept an optional leading colon
	digits := strings.TrimPrefix(port, ":")
	if digits == "" {
		return "", fmt.Errorf("invalid port %q: must be numeric and within 1-65535", port)
	}

	// The value must contain only numeric characters
	if strings.Trim(digits, "0123456789") != "" {
		return "", fmt.Errorf("invalid port %q: must be numeric and within 1-65535", port)
	}

	// Parse the numeric value (also guards against integer overflow) and enforce the valid TCP port range
	n, err := strconv.Atoi(digits)
	if err != nil || n < 1 || n > 65535 {
		return "", fmt.Errorf("invalid port %q: must be numeric and within 1-65535", port)
	}

	// Return the normalized port with exactly one leading colon
	return ":" + strconv.Itoa(n), nil
}

func main() {
	fmt.Println("Initializing server...")

	port := os.Getenv("PORT")
	
	normalizedPort, err := normalizePort(port)
	if err != nil {
		log.Fatalf("Failed to normalize port: %v", err)
	}

	mux := http.NewServeMux()

	controllers.InitialzeControllers(mux)

	server := &http.Server{
		Addr:    normalizedPort,
		Handler: mux,
	}

	log.Printf("server started on %v", normalizedPort)
	log.Fatal(server.ListenAndServe())
}