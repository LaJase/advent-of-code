package mathx_test

import (
	"testing"

	"github.com/LaJase/advent-of-code/shared/go/mathx"
)

func TestMod(t *testing.T) {
	tests := []struct {
		a, m, want int
	}{
		{a: 42, m: 100, want: 42},
		{a: 0, m: 100, want: 0},
		{a: 100, m: 100, want: 0},
		{a: 1050, m: 100, want: 50},
		{a: -18, m: 100, want: 82},
		{a: -100, m: 100, want: 0},
		{a: -1050, m: 100, want: 50},
	}
	for _, tt := range tests {
		if got := mathx.Mod(tt.a, tt.m); got != tt.want {
			t.Errorf("Mod(%d, %d) = %d, want %d", tt.a, tt.m, got, tt.want)
		}
	}
}
