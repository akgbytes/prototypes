package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

func sseHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("content-type", "text/event-stream")
	w.Header().Add("cache-control", "no-cache")
	w.Header().Add("connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	ticker := time.NewTicker(time.Duration(2) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case t := <-ticker.C:
			fmt.Fprintf(w, "data %s\n\n", t.Format(time.RFC3339))
			flusher.Flush()

		case <-r.Context().Done():
			return

		}
	}

}

func main() {

	mux := http.NewServeMux()
	// b := NewBroadCaster()

	// go b.Run()
	// go func() {
	// 	ticker := time.NewTicker(time.Second * time.Duration(4))
	// 	for t := range ticker.C {
	// 		b.publish <- t.Format(time.RFC3339)
	// 	}
	// }()

	// mux.HandleFunc("/events", b.sseHandler)

	mux.HandleFunc("/logs", sseHandler)
	log.Print("starting server on 8080")
	err := http.ListenAndServe(":8080", cors(mux))
	log.Fatal(err)
}
