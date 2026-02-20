package main

import (
	"fmt"
	"sort"
)

func main() {
	var t int
	fmt.Scan(&t)

	for i := 0; i < t; i++ {
		var n int
		fmt.Scan(&n)

		rumah := make([]int, n)
		for j := 0; j < n; j++ {
			fmt.Scan(&rumah[j])
		}

		sort.Ints(rumah)

		for _, nomor := range rumah {
			fmt.Print(nomor, " ")
		}
		fmt.Println()
	}
}
