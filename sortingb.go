package main

import (
	"fmt"
	"sort"
)

func main() {
	var n int
	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		var m int
		fmt.Scan(&m)

		angka := make([]int, m)
		for j := 0; j < m; j++ {
			fmt.Scan(&angka[j])
		}

		var ganjil []int
		var genap []int

		for _, x := range angka {
			if x%2 == 0 {
				genap = append(genap, x)
			} else {
				ganjil = append(ganjil, x)
			}
		}

		sort.Sort(sort.Reverse(sort.IntSlice(ganjil)))
		sort.Ints(genap)

		for _, x := range ganjil {
			fmt.Print(x, " ")
		}
		for i, x := range genap {
			fmt.Print(x)
			if i != len(genap)-1 {
				fmt.Print(" ")
			}
		}
		fmt.Println()
	}
}
