package utils

func Fibonacci(n int) int {

	if n < 0 {
		return 0
	} else {

		a := 0
		b := 1

		for i := 0; i < n; i = i + 1 {
			a, b = b, a+b
		}

		return a

	}

}
