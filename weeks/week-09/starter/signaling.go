package main

import (
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(_ *http.Request) bool { return true },
}

var (
	mu      sync.Mutex
	clients = map[*websocket.Conn]bool{}
)

func wsHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	mu.Lock()
	clients[conn] = true
	mu.Unlock()
	log.Println("client connected")

	defer func() {
		mu.Lock()
		delete(clients, conn)
		mu.Unlock()
		_ = conn.Close()
		log.Println("client disconnected")
	}()

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			return
		}

		mu.Lock()
		for c := range clients {
			if c == conn {
				continue
			}
			if err := c.WriteMessage(websocket.TextMessage, msg); err != nil {
				_ = c.Close()
				delete(clients, c)
			}
		}
		mu.Unlock()
	}
}

func main() {
	http.HandleFunc("/ws", wsHandler)
	log.Println("signaling server on :8765")
	log.Fatal(http.ListenAndServe(":8765", nil))
}
