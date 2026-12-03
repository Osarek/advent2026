package day2_test

import (
	"osarek/advent26/day2"
	"testing"
)

func TestRearrang(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		program string
		want    string
	}{
		{
			name:    "example 1",
			program: "vrvbvg",
			want:    "rvvvbg",
		},
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := day2.Rearrang(tt.program)
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("Rearrang() = %v, want %v", got, tt.want)
			}
		})
	}
}
