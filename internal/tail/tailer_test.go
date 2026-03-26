package tail

import "testing"

func TestExtractLevel(t *testing.T) {
	tests := []struct {
		line     string
		expected string
	}{
		{"2023-01-01 ERROR: something failed", "ERROR"},
		{"[CRITICAL] system is burning", "CRITICAL"},
		{"just a normal INFO message", "INFO"},
		{"warning: this is a warn", "WARN"}, // Case insensitive check
		{"debug message here", "DEBUG"},    // Default
	}

	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			got := extractLevel(tt.line)
			if got != tt.expected {
				t.Errorf("extractLevel(%q) = %q; want %q", tt.line, got, tt.expected)
			}
		})
	}
}


func BenchmarkExtractLevel(b *testing.B) {
	line := "2023-01-01 12:00:00 ERROR: Something went wrong here"
	for i := 0; i < b.N; i++ {
		extractLevel(line)
	}
}

