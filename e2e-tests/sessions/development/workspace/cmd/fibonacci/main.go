package main

import "fmt"
import "os"

import "example.com/fibonacci/utils"

func main() {

	if len(os.Args) < 2 {
		fmt.Println("usage: fibonacci <n>")
	} else {

		n := 0
		_, _ = fmt.Sscanf(os.Args[1], "%d", &n)
		fmt.Printf("%d\n", utils.Fibonacci(n))

	}

}
