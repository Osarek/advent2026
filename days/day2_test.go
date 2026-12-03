package days

import (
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
			got := Rearrang(tt.program)
			// TODO: update the condition below to compare got with tt.want.
			if tt.want != got {
				t.Errorf("Rearrang() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDay2(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		program string
		want    int
	}{
		// TODO: Add test cases.
		{
			name:    "example day2.1.1",
			program: "roygbv",
			want:    11,
		},
		{
			name:    "example day2.1.2",
			program: "vbgyor",
			want:    30,
		},
		{
			name:    "example day2.1.3",
			program: "vvvvvv",
			want:    35,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Day2(tt.program)
			// TODO: update the condition below to compare got with tt.want.
			if tt.want != got {
				t.Errorf("Day2() = %v, want %v", got, tt.want)
			}
		})
	}
}
