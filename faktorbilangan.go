package main

import "fmt"

func faktorBilangan(n, i int) {
	if i > n {
		return
	}
	if n%i == 0 {
		fmt.Print(i, " ")
	}
	faktorBilangan(n, i+1)
}

func main() {
	var n int
	fmt.Print("")
	fmt.Scan(&n)
	fmt.Print("")
	faktorBilangan(n, 1)
	fmt.Println()
}
