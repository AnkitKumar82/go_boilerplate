package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/AnkitKumar82/go_boilerplate/controllers"
)

// normalizePort normalizes the port value to ensure it's in the correct format for http.Server.Addr
// It accepts both "8080" and ":8080" formats and returns ":8080" as default when empty
func normalizePort(port string) (string, error) {
	if port == "" {
		return ":8080", nil
	}

	// If port already starts with ":", return as-is
	if port[0] == ':' {
		return port, nil
	}

	// Otherwise prepend ":" to make it a valid address format
	return ":" + port, nil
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