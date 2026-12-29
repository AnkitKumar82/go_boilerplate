package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/AnkitKumar82/go_boilerplate/controllers"
)

// normalizePort accepts a decimal port with an optional leading colon and
// returns an address for http.Server. Only an empty value defaults to :8080.
func normalizePort(port string) (string, error) {
	if port == "" {
		return ":8080", nil
	}

	digits := strings.TrimPrefix(port, ":")
	n, err := strconv.ParseUint(digits, 10, 16)
	if errors.Is(err, strconv.ErrSyntax) {
		return "", fmt.Errorf("invalid port %q: expected decimal digits after an optional colon", port)
	}
	if err != nil || n == 0 {
		return "", fmt.Errorf("port %q must be between 1 and 65535", port)
	}

	return ":" + digits, nil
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
