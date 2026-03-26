package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"

	"github.com/geeksuite/geekWatch/internal/hub"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all for local dev
	},
}

type Client struct {
	conn *websocket.Conn
	send chan []byte
}

type Server struct {
	clients    map[*Client]bool
	clientsMux sync.Mutex
	hub        *hub.Hub
}

func NewServer(h *hub.Hub) *Server {
	return &Server{
		clients: make(map[*Client]bool),
		hub:     h,
	}
}

func (s *Server) HandleWS(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Printf("Upgrade error: %v\n", err)
		return
	}

	client := &Client{
		conn: conn,
		send: make(chan []byte, 256),
	}

	s.clientsMux.Lock()
	s.clients[client] = true
	s.clientsMux.Unlock()

	// Start writer goroutine for this client
	go func() {
		defer func() {
			s.clientsMux.Lock()
			delete(s.clients, client)
			s.clientsMux.Unlock()
			client.conn.Close()
		}()
		for message := range client.send {
			if err := client.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}
		}
	}()

	// Keep connection alive/wait for close
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			break
		}
	}
	
	// Tidy up when read fails
	close(client.send)
}

func (s *Server) Start(port string) error {
	http.HandleFunc("/ws", s.HandleWS)
	fmt.Printf("WebSocket server starting on port %s...\n", port)
	return http.ListenAndServe(port, nil)
}

func (s *Server) Broadcast(event hub.LogEvent) {
	data, _ := json.Marshal(event)
	
	s.clientsMux.Lock()
	defer s.clientsMux.Unlock()

	for client := range s.clients {
		select {
		case client.send <- data:
		default:
			// If the send buffer is full, drop the message and close connection
			close(client.send)
			delete(s.clients, client)
		}
	}
}

