package main

import "fmt"

func main() {
	var angka int
	himpunan1 := []int{}
	himpunan2 := []int{}
	cekDuplikat := map[int]bool{}

	// Masukkan himpunan pertama
	for {
		fmt.Scan(&angka)
		if cekDuplikat[angka] {
			break
		}
		cekDuplikat[angka] = true
		himpunan1 = append(himpunan1, angka)
	}

	// Reset map untuk cek duplikat himpunan kedua
	cekDuplikat = map[int]bool{}

	// Masukkan himpunan kedua
	for {
		fmt.Scan(&angka)
		if cekDuplikat[angka] {
			break
		}
		cekDuplikat[angka] = true
		himpunan2 = append(himpunan2, angka)
	}

	// Cetak irisan himpunan
	for _, a := range himpunan1 {
		for _, b := range himpunan2 {
			if a == b {
				fmt.Print(a, " ")
			}
		}
	}
}
