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

type Server struct {
	clients    map[*websocket.Conn]bool
	clientsMux sync.Mutex
	hub        *hub.Hub
}

func NewServer(h *hub.Hub) *Server {
	return &Server{
		clients: make(map[*websocket.Conn]bool),
		hub:     h,
	}
}

func (s *Server) HandleWS(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Printf("Upgrade error: %v\n", err)
		return
	}
	defer conn.Close()

	s.clientsMux.Lock()
	s.clients[conn] = true
	s.clientsMux.Unlock()

	defer func() {
		s.clientsMux.Lock()
		delete(s.clients, conn)
		s.clientsMux.Unlock()
	}()

	// Keep connection alive/wait for close
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			break
		}
	}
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
		err := client.WriteMessage(websocket.TextMessage, data)
		if err != nil {
			fmt.Printf("Broadcast error: %v\n", err)
			client.Close()
			delete(s.clients, client)
		}
	}
}
