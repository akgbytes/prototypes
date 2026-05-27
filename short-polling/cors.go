package main

import "net/http"

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// allow frontend origin
		w.Header().Set("Access-Control-Allow-Origin", "http://127.0.0.1:44721")

		// allowed methods
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")

		// allowed headers
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// browser sends OPTIONS preflight request
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
