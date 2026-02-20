package main

import "fmt"

func main() {
	var n int
	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		var m int
		fmt.Scan(&m)

		data := make([]int, m)
		for j := 0; j < m; j++ {
			fmt.Scan(&data[j])
		}

		for a := 0; a < m-1; a++ {
			min := a
			for b := a + 1; b < m; b++ {
				if data[b] < data[min] {
					min = b
				}
			}
			data[a], data[min] = data[min], data[a]
		}

		for _, v := range data {
			fmt.Print(v, " ")
		}
		fmt.Println()
	}
}
