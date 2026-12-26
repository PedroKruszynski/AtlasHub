package layouts

import (
	"math"
	"testing"
)

func TestNewMarginLayout(t *testing.T) {
	tests := []struct {
		name    string
		percent float32
		wantErr bool
	}{
		{name: "zero", percent: 0},
		{name: "valid margin", percent: 0.1},
		{name: "negative", percent: -0.1, wantErr: true},
		{name: "half", percent: 0.5, wantErr: true},
		{name: "above half", percent: 0.6, wantErr: true},
		{name: "not a number", percent: float32(math.NaN()), wantErr: true},
		{name: "positive infinity", percent: float32(math.Inf(1)), wantErr: true},
		{name: "negative infinity", percent: float32(math.Inf(-1)), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			layout, err := NewMarginLayout(tt.percent)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewMarginLayout(%v) error = %v, wantErr %v", tt.percent, err, tt.wantErr)
			}
			if err == nil && layout == nil {
				t.Fatal("NewMarginLayout returned nil layout without error")
			}
		})
	}
}
