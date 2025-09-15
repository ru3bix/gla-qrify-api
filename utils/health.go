package utils

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

// healthCheck performs a health check by calling the /ping endpoint
func HealthCheck(port string) {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	url := fmt.Sprintf("http://localhost:%s/ping", port)

	resp, err := client.Get(url)
	if err != nil {
		fmt.Printf("Health check failed: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		fmt.Println("Health check passed")
		os.Exit(0)
	} else {
		fmt.Printf("Health check failed: received status code %d\n", resp.StatusCode)
		os.Exit(1)
	}
}
