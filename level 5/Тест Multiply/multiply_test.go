package main

import "testing"

func TestMultiply(t *testing.T) {
	got := Multiply(3, 4)
	expected := 12
	if got != expected {
		t.Fatalf("Multiply(1, 3)=%d, want %d", got, expected)
	}
}
