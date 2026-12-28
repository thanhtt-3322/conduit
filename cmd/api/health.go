package main

import (
	"net/http"
	"os"
	"time"
)

// ping trả exit code 0 khi server trong cùng container trả lời. Image
// distroless không có shell hay curl nên chính binary phải làm việc này.
func ping() int {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	client := &http.Client{Timeout: 2 * time.Second}
	res, err := client.Get("http://localhost:" + port + "/api/ping")
	if err != nil {
		return 1
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}
