package hub

import (
	"sync"
	"testing"
	"time"
)

func TestHubConcurrency(t *testing.T) {
	const numWorkers = 5
	const numEventsPerWorker = 100
	h := NewHub(numWorkers * numEventsPerWorker)

	var count int
	var mu sync.Mutex
	h.Broadcast = func(e LogEvent) {
		mu.Lock()
		count++
		mu.Unlock()
	}

	h.RunProcessors(numWorkers)

	var wg sync.WaitGroup
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < numEventsPerWorker; j++ {
				h.EventStream <- LogEvent{Source: "test", Message: "hi"}
			}
		}()
	}

	wg.Wait()
	
	// Give processors time to finish
	time.Sleep(100 * time.Millisecond)

	mu.Lock()
	finalCount := count
	mu.Unlock()

	expected := numWorkers * numEventsPerWorker
	if finalCount != expected {
		t.Errorf("Expected %d events, got %d", expected, finalCount)
	}
}
