package ansifonts

import (
	"reflect"
	"testing"
)

// Glyph rows may have different widths (e.g. an editor trimmed trailing
// spaces from a custom .bit font). Downscaling must not panic on them.
func TestScaleCharacterHalfRaggedRows(t *testing.T) {
	tests := []struct {
		name   string
		bitmap []string
		want   []string
	}{
		{"shorter second row", []string{"██", " "}, []string{"▀"}},
		{"empty middle row", []string{"██", "", "██"}, []string{"▀", "▀"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := scaleCharacter(tt.bitmap, 0.5)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("scaleCharacter(%q, 0.5) = %q, want %q", tt.bitmap, got, tt.want)
			}
		})
	}
}
