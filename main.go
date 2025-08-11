package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

func main() {
	// Set up the SSE endpoint
	http.HandleFunc("/events", handleSSE)

	// Start the server
	log.Println("Server running on http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}

func handleSSE(w http.ResponseWriter, r *http.Request) {
	// Set headers for SSE
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	} else {
		log.Println("ResponseWriter does not support flushing")
		return
	}

	fmt.Fprintf(w, "event: message\ndata: {\"message\": \"Connected to SSE!\"}\n\n")
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}

	// every 3 seconds
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	// Handle client disconnect
	notify := w.(http.CloseNotifier).CloseNotify()
	for {
		select {
		case <-notify:
			log.Println("Client disconnected")
			return
		case t := <-ticker.C:
			// Send an update event
			data := fmt.Sprintf("{\"timestamp\": %q, \"message\": \"Update #%d\"}", t.Format(time.RFC3339), time.Now().Nanosecond()%100)
			fmt.Fprintf(w, "event: update\ndata: %s\n\n", data)
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
		}
	}
}
