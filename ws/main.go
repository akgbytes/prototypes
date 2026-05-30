package main

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// Client represents a single connected WebSocket client
type Client struct {
	conn *websocket.Conn
	send chan []byte
}

type Message struct {
	sender *Client
	msg    []byte
}

type Broadcaster struct {
	clients     map[*Client]struct{}
	subscribe   chan *Client
	unsubscribe chan *Client
	publish     chan Message
}

func NewBroadcaster() *Broadcaster {
	return &Broadcaster{
		clients:     make(map[*Client]struct{}),
		subscribe:   make(chan *Client),
		unsubscribe: make(chan *Client),
		publish:     make(chan Message),
	}
}

// Run is the single goroutine that owns the clients map
func (b *Broadcaster) Run() {
	for {
		select {
		case client := <-b.subscribe:
			b.clients[client] = struct{}{}
			log.Println("client connected, total:", len(b.clients))

		case client := <-b.unsubscribe:
			delete(b.clients, client)
			close(client.send)
			log.Println("client disconnected, total:", len(b.clients))

		case msg := <-b.publish:
			for client := range b.clients {
				if client != msg.sender {
					select {
					case client.send <- msg.msg:
					default:
						// client too slow, drop and disconnect
						delete(b.clients, client)
						close(client.send)
					}
				}
			}
		}
	}
}

// readLoop runs per client — forwards incoming messages to the broadcaster
func (b *Broadcaster) readLoop(client *Client) {
	defer func() {
		b.unsubscribe <- client
		client.conn.Close()
	}()

	for {
		_, msg, err := client.conn.ReadMessage()
		if err != nil {
			return // client disconnected
		}
		b.publish <- Message{sender: client, msg: msg}
	}
}

// writeLoop runs per client — drains the send channel into the WS connection
func writeLoop(client *Client) {
	defer client.conn.Close()

	for msg := range client.send {
		err := client.conn.WriteMessage(websocket.TextMessage, msg)
		if err != nil {
			return
		}
	}
}

func (b *Broadcaster) wsHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("upgrade failed:", err)
		return
	}

	client := &Client{
		conn: conn,
		send: make(chan []byte, 8),
	}

	b.subscribe <- client

	go b.readLoop(client)
	writeLoop(client) // runs on the handler goroutine
}

func main() {
	b := NewBroadcaster()
	go b.Run()

	http.HandleFunc("/ws", b.wsHandler)
	log.Println("starting server on :8080")
	http.ListenAndServe(":8080", nil)
}
