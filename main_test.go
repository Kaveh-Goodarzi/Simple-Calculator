package main

import "testing"

func TestAdd(t *testing.T) {
	result := add(2, 3)
	expected := 5

	if result != expected {
		t.Errorf("add(2, 3) = %d; want %d", result, expected)
	}
}

func TestSubtract(t *testing.T) {
	result := subtract(10, 4)
	expected := 6

	if result != expected {
		t.Errorf("subtract(10, 4) = %d; want %d", result, expected)
	}
}

func TestMultiply(t *testing.T) {
	result := multiply(3, 4)
	expected := 12

	if result != expected {
		t.Errorf("multiply(3, 4) = %d; want %d", result, expected)
	}
}

func TestDivide(t *testing.T) {
	result, err := divide(10, 2)
	expected := 5.0

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result != expected {
		t.Errorf("divide(10, 2) = %.2f; want %.2f", result, expected)
	}
}

func TestDivideByZero(t *testing.T) {
	_, err := divide(10, 0)

	if err == nil {
		t.Errorf("expected error for division by zero")
	}
}
