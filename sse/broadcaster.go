package main

import (
	"fmt"
	"net/http"
)

type Broadcaster struct {
	clients     map[chan string]struct{}
	publish     chan string
	subscribe   chan chan string
	unsubscribe chan chan string
}

func NewBroadCaster() *Broadcaster {
	return &Broadcaster{
		clients:     make(map[chan string]struct{}),
		publish:     make(chan string),
		subscribe:   make(chan chan string),
		unsubscribe: make(chan chan string),
	}
}

func (b *Broadcaster) Run() {
	for {
		select {
		case client := <-b.subscribe:
			b.clients[client] = struct{}{}

		case client := <-b.unsubscribe:
			delete(b.clients, client)
			close(client)

		case msg := <-b.publish:
			for c := range b.clients {
				c <- msg
			}
		}
	}
}

func (b *Broadcaster) sseHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("content-type", "text/event-stream")
	w.Header().Add("cache-control", "no-cache")
	w.Header().Add("connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	clientCh := make(chan string, 8)

	// Subscribe
	b.subscribe <- clientCh

	// Defer Unsubscribe
	defer func() {
		b.unsubscribe <- clientCh
	}()

	for {
		select {
		case msg := <-clientCh:
			fmt.Fprintf(w, "data %s\n\n", msg)
			flusher.Flush()
		case <-r.Context().Done():
			return
		}
	}
}
