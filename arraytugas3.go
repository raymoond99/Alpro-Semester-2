package main

import (
	"fmt"
)

func main() {
	var klub1, klub2 string
	fmt.Print("Klub A : ")
	fmt.Scan(&klub1)
	fmt.Print("Klub B : ")
	fmt.Scan(&klub2)

	var skor1, skor2 int
	var hasil []string
	var i int

	// Input semua skor pertandingan
	for {
		fmt.Printf("Pertandingan %d : ", i+1)
		fmt.Scan(&skor1, &skor2)

		// Hentikan input jika salah satu skor negatif
		if skor1 < 0 || skor2 < 0 {
			break
		}

		// Tentukan hasil pertandingan
		if skor1 > skor2 {
			hasil = append(hasil, klub1)
		} else if skor2 > skor1 {
			hasil = append(hasil, klub2)
		} else {
			hasil = append(hasil, "Draw")
		}

		i++
	}

	// Tampilkan hasil pertandingan setelah input selesai
	fmt.Println("\nDaftar hasil pertandingan:")
	for i, h := range hasil {
		fmt.Printf("Hasil %d : %s\n", i+1, h)
	}

	fmt.Println("Pertandingan selesai")
}
