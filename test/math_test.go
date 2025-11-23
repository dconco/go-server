package test

import "testing"

func Add(a int, b int) int {
	return a + b
}

func TestAdd(t *testing.T) {
	result := Add(2, 5)
	expected := 7

	if result != expected {
		t.Errorf("Expected %d, got %d", expected, result)
	}
}
