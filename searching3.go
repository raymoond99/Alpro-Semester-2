package main

import "fmt"

func main() {
	var n int
	var berat [100]float64

	fmt.Print("Masukkan banyak data berat balita: ")
	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		fmt.Printf("Masukan Berat balita ke-%d: ", i+1)
		fmt.Scan(&berat[i])
	}

	min := berat[0]
	max := berat[0]
	total := berat[0]

	for i := 1; i < n; i++ {
		if berat[i] < min {
			min = berat[i]
		}
		if berat[i] > max {
			max = berat[i]
		}
		total += berat[i]
	}

	rata := total / float64(n)

	fmt.Printf("Berat Balita minimum: %.2f kg\n", min)
	fmt.Printf("Berat Balita maksimum: %.2f kg\n", max)
	fmt.Printf("Rerata berat Balita: %.2f kg\n", rata)
}
