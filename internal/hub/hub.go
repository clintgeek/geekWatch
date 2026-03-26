package hub

import (
	"fmt"
)

type Hub struct {
	EventStream chan LogEvent
	Broadcast   func(LogEvent)
}

func NewHub(bufferSize int) *Hub {
	return &Hub{
		EventStream: make(chan LogEvent, bufferSize),
		Broadcast:   func(e LogEvent) {}, // Default no-op
	}
}

func (h *Hub) RunProcessors(workers int) {
	for i := 0; i < workers; i++ {
		go func(workerID int) {
			for event := range h.EventStream {
				// 1. Log to console
				fmt.Printf("[Worker %d] [%s] %s: %s\n", workerID, event.Source, event.Level, event.Message)
				
				// 2. Broadcast to sinks (WebSocket)
				h.Broadcast(event)
			}
		}(i)
	}
}

