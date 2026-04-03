package main

import "fmt"

func fibonacciRekursif(n int) int {
	if n <= 1 {
		return n
	}

	return fibonacciRekursif(n-1) + fibonacciRekursif(n-2)
}

func main() {
	var n int
	fmt.Scan(&n)
	fmt.Println(fibonacciRekursif(n))
}
