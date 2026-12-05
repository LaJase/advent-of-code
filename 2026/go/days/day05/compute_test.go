// Internal test (package day05, not day05_test) so it can reach the
// unexported computeAction and button.
package day05

import "testing"

func TestComputeAction(t *testing.T) {
	tests := []struct {
		name   string
		screen int
		b      button
		want   int
	}{
		// Examples from the statement.
		{"append on 0 replaces it", 0, button{Append, 3, 0}, 3},
		{"append twice", 3, button{Append, 3, 0}, 33},
		{"multiply 0", 0, button{Multiply, 11, 0}, 0},
		{"multiply", 123, button{Multiply, 11, 0}, 1353},
		{"divide rounds down", 118, button{Divide, 7, 0}, 16},
		{"divide again", 16, button{Divide, 7, 0}, 2},
		{"replace all", 101, button{Replace, 1, 8}, 808},
		{"replace the 0 screen", 0, button{Replace, 0, 8}, 8},
		{"oct", 123, button{Oct, 0, 0}, 173},
		{"oct twice", 173, button{Oct, 0, 0}, 255},
		{"bksp", 26, button{Bksp, 0, 0}, 2},
		{"bksp last digit gives 0", 2, button{Bksp, 0, 0}, 0},
		{"bksp on 0 stays 0", 0, button{Bksp, 0, 0}, 0},

		// Not from the statement.
		{"replace digit absent", 123, button{Replace, 9, 1}, 123},
		{"oct of 0", 0, button{Oct, 0, 0}, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := computeAction(tt.screen, tt.b); got != tt.want {
				t.Errorf("computeAction(%d, %v) = %d, want %d", tt.screen, tt.b, got, tt.want)
			}
		})
	}
}
