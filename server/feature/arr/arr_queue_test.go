package arr

import "testing"

func TestCalcArrProgress_EdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		size     float64
		sizeLeft float64
		want     int
	}{
		{"zero size returns 0", 0, 0, 0},
		{"negative size returns 0", -10, 0, 0},
		{"half complete", 100, 50, 50},
		{"fully complete", 100, 0, 100},
		{"left exceeds size clamped to 0", 100, 150, 0},
		{"negative left clamped to 100", 100, -10, 100},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := calcArrProgress(tc.size, tc.sizeLeft); got != tc.want {
				t.Fatalf("calcArrProgress(%v, %v) = %d, want %d", tc.size, tc.sizeLeft, got, tc.want)
			}
		})
	}
}
