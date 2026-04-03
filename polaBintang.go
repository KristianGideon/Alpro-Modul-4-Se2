package main

import "fmt"

func polaBintang(n int) {
	if n == 0 {
		return
	}
	polaBintang(n - 1)
	for i := 1; i <= n; i++ {
		fmt.Print("*")
	}
	fmt.Println()
}
func main() {
	var input int
	fmt.Scan(&input)
	polaBintang(input)
}
