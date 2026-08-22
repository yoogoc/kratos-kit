package log

import (
	"bytes"
	"strings"
	"testing"
)

func TestHandlerType(t *testing.T) {
	tests := []struct {
		name string
		kind string
		json bool
	}{
		{name: "json default", json: true},
		{name: "json", kind: "json", json: true},
		{name: "text", kind: "text"},
		{name: "plain alias", kind: "plain"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var output bytes.Buffer
			logger := New(Options{Type: tt.kind, Writer: &output})
			logger.Info("hello")
			isJSON := strings.HasPrefix(output.String(), "{")
			if isJSON != tt.json {
				t.Fatalf("output = %q, json = %v", output.String(), tt.json)
			}
		})
	}
}
