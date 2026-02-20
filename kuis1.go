package main

import "fmt"

func main() {
	var nama [5]string
	var nilai [5]int

	for i := 0; i < 5; i++ {
		fmt.Scan(&nama[i], &nilai[i])
	}

	max := nilai[0]
	min := nilai[0]
	namaMax := nama[0]
	namaMin := nama[0]

	for i := 1; i < 5; i++ {
		if nilai[i] > max {
			max = nilai[i]
			namaMax = nama[i]
		}
		if nilai[i] < min {
			min = nilai[i]
			namaMin = nama[i]
		}
	}

	fmt.Println("+----------------------------------------+")
	fmt.Println("|              Nilai Siswa               |")
	fmt.Println("+----------------------------------------+")
	fmt.Printf("| Siswa dengan nilai tertinggi: %s (%d) |\n", namaMax, max)
	fmt.Printf("| Siswa dengan nilai terendah: %s (%d)  |\n", namaMin, min)
	fmt.Println("+----------------------------------------+")
}
