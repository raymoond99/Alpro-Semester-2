package main

import "fmt"

func main() {
	var n int
	fmt.Print("Jumlah kelinci: ")
	fmt.Scan(&n)

	var berat [1000]float64

	for i := 0; i < n; i++ {
		fmt.Print("Berat kelinci ke-", i+1, ": ")
		fmt.Scan(&berat[i])
	}

	min := berat[0]
	max := berat[0]

	for i := 1; i < n; i++ {
		if berat[i] < min {
			min = berat[i]
		}
		if berat[i] > max {
			max = berat[i]
		}
	}

	fmt.Println("Terkecil:", min)
	fmt.Println("Terbesar:", max)
}
