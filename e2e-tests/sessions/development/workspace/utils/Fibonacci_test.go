package utils

import "testing"

func TestFibonacci(t *testing.T) {

	if Fibonacci(10) == 55 {
		return
	} else {
		t.Fatalf("expected 55")
	}

}
