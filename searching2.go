package main

import "fmt"

func main() {
	var x, y int
	fmt.Print("Masukkan jumlah ikan dan jumlah ikan per wadah (x dan y): ")
	fmt.Scan(&x, &y)

	berat := make([]float64, x)
	fmt.Println("Masukkan berat masing-masing ikan:")
	for i := 0; i < x; i++ {
		fmt.Scan(&berat[i])
	}

	totalSemua := 0.0
	jumlahWadah := (x + y - 1) / y

	fmt.Print("Total berat ikan tiap wadah: ")
	for i := 0; i < x; i += y {
		total := 0.0
		for j := i; j < i+y && j < x; j++ {
			total += berat[j]
		}
		fmt.Printf("%.2f ", total)
		totalSemua += total
	}

	rata := totalSemua / float64(jumlahWadah)
	fmt.Printf("\nRata-rata berat ikan tiap wadah: %.2f\n", rata)
}
