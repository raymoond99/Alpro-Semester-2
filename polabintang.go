package main

import "fmt"

func cetakBintang(n int) {
	if n == 0 {
		return
	}
	fmt.Print("*")
	cetakBintang(n - 1)
}

func polaBintang(n int) {
	if n == 0 {
		return
	}
	polaBintang(n - 1)
	cetakBintang(n)
	fmt.Println()
}

func main() {
	var n int
	fmt.Print("")
	fmt.Scan(&n)
	polaBintang(n)
}
