package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"
)

type Response struct {
	Message string `json:"message"`
}

type StockPriceResponse struct {
	Price     int   `json:"price"`
	Timestamp int64 `json:"timestamp"`
}

func main() {

	stockPrice := 25

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json")

		res := Response{
			Message: "i'm alive",
		}

		json.NewEncoder(w).Encode(res)

	})

	mux.HandleFunc("GET /stock/price", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json")

		res := StockPriceResponse{
			Price:     stockPrice,
			Timestamp: time.Now().Unix(),
		}

		json.NewEncoder(w).Encode(res)
	})

	mux.HandleFunc("POST /stock/price/{price}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json")

		price, err := strconv.Atoi(r.PathValue("price"))
		if err != nil {
			http.Error(w, "invalid price", http.StatusBadRequest)
			return
		}

		stockPrice = price

		res := Response{
			Message: "stock updated",
		}

		json.NewEncoder(w).Encode(res)
	})

	log.Print("starting server on 8000")
	err := http.ListenAndServe(":8000", cors(mux))
	log.Fatal(err)
}
