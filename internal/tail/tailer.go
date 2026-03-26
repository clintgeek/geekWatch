package tail

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/geeksuite/geekWatch/internal/hub"
	"github.com/nxadm/tail"
)

func StartTailing(ctx context.Context, filePath string, sourceName string, eventHub *hub.Hub) {
	t, err := tail.TailFile(filePath, tail.Config{
		Follow: true,
		ReOpen: true, // Handle log rotation
	})
	if err != nil {
		fmt.Printf("Error tailing file %s: %v\n", filePath, err)
		return
	}

	go func() {
		<-ctx.Done()
		t.Stop()
	}()

	for line := range t.Lines {
		if line.Text == "" {
			continue
		}
		level := extractLevel(line.Text)
		eventHub.EventStream <- hub.LogEvent{
			Source:    sourceName,
			Level:     level,
			Message:   line.Text,
			Timestamp: time.Now(),
		}
	}
}


func extractLevel(line string) string {
	searchSpace := line
	if len(line) > 50 {
		searchSpace = line[:50]
	}
	upperLine := strings.ToUpper(searchSpace)
	if strings.Contains(upperLine, "CRITICAL") {
		return "CRITICAL"
	}
	if strings.Contains(upperLine, "ERROR") {
		return "ERROR"
	}
	if strings.Contains(upperLine, "WARN") {
		return "WARN"
	}
	if strings.Contains(upperLine, "INFO") {
		return "INFO"
	}
	return "DEBUG"
}
