package main

import "fmt"

func bilanganGanjil(n, i int) {
	if i > n {
		return
	}
	fmt.Print(i, " ")
	bilanganGanjil(n, i+2)
}

func main() {
	var n int
	fmt.Print("")
	fmt.Scan(&n)
	fmt.Print("")
	bilanganGanjil(n, 1)
	fmt.Println()
}
