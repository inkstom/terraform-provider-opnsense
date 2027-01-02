package acctest

import (
	"reflect"
	"testing"
)

func TestSettingsBody(t *testing.T) {
	got := settingsBody(map[string]any{
		"svc": map[string]any{
			"general": map[string]any{
				"enabled": "1",
				"level": map[string]any{
					"":     map[string]any{"value": "none", "selected": 0},
					"info": map[string]any{"value": "Info", "selected": 1},
				},
				"protocols": map[string]any{
					"udp":  map[string]any{"value": "UDP", "selected": "1"},
					"tcp":  map[string]any{"value": "TCP", "selected": true},
					"sctp": map[string]any{"value": "SCTP", "selected": 0},
				},
				"relation": []any{},
				"empty":    map[string]any{},
			},
			"items": map[string]any{
				"item": map[string]any{
					"0b0c1d2e-3f40-4152-8637-48495a5b6c7d": map[string]any{"name": "x"},
				},
			},
		},
	})
	want := map[string]any{
		"svc": map[string]any{
			"general": map[string]any{
				"enabled":   "1",
				"level":     "info",
				"protocols": "tcp,udp",
			},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("settingsBody = %v, want %v", got, want)
	}
}
