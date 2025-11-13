package main

import "testing"

func TestSum(t *testing.T) {
	got := Sum(1, 3)
	expected := 3
	if got != expected {
		t.Fatalf("Sum(1, 3)= %q, want %q", got, expected)
	}
}
