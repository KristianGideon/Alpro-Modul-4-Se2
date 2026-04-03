package main

import "fmt"

func bilanganGanjil(n int) {
	if n == 0 {
		return
	}
	bilanganGanjil(n - 1)
	if n%2 == 1 {
		fmt.Print(n, " ")
	}
}

func main() {
	var n int
	fmt.Scan(&n)
	bilanganGanjil(n)
}
