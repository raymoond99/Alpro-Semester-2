package main

import "fmt"

func barisanBilangan(n int) {
	if n == 1 {
		fmt.Print(n, " ")
		return
	}
	fmt.Print(n, " ")
	barisanBilangan(n - 1)
	fmt.Print(n, " ")
}

func main() {
	var n int
	fmt.Print("")
	fmt.Scan(&n)
	fmt.Print("")
	barisanBilangan(n)
	fmt.Println()
}
