package tail

import (
	"fmt"
	"strings"
	"time"

	"github.com/geeksuite/geekWatch/internal/hub"
	"github.com/nxadm/tail"
)

func StartTailing(filePath string, sourceName string, eventHub *hub.Hub) {
	t, err := tail.TailFile(filePath, tail.Config{
		Follow: true,
		ReOpen: true, // Handle log rotation
	})
	if err != nil {
		fmt.Printf("Error tailing file %s: %v\n", filePath, err)
		return
	}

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
	upperLine := strings.ToUpper(line)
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
