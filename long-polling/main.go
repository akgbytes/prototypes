package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

type Response struct {
	Message string `json:"message"`
}

type StockPriceResponse struct {
	Status    string `json:"status"`
	Timestamp int64  `json:"timestamp"`
}

func main() {

	status := "sleeping"

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json")

		res := Response{
			Message: "i'm alive",
		}

		json.NewEncoder(w).Encode(res)

	})

	mux.HandleFunc("GET /poll", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json")

		for {
			if status != "sleeping" {
				break
			}
			time.Sleep(1 * time.Second)
		}

		res := StockPriceResponse{
			Status:    status,
			Timestamp: time.Now().Unix(),
		}

		status = "sleeping"

		json.NewEncoder(w).Encode(res)
	})

	mux.HandleFunc("POST /poll/{s}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json")

		s := r.PathValue("s")

		status = s

		res := Response{
			Message: "status updated",
		}

		json.NewEncoder(w).Encode(res)
	})

	log.Print("starting server on 8080")
	err := http.ListenAndServe(":8080", cors(mux))
	log.Fatal(err)
}
