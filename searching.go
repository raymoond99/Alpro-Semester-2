package main

import "fmt"

func nilai(data [][]int) {
	max := data[0][0]
	row, col := 0, 0

	for i := range data {
		for j := range data[i] {
			if data[i][j] > max {
				max = data[i][j]
				row, col = i, j
			}
		}
	}

	fmt.Println("Nilai Tertinggi:", max)
	fmt.Printf("PADA INDEX :%d.%d\n", row+1, col+1)
}

func main() {
	a := [][]int{{1, 9}, {4, 5}}
	nilai(a)
}
