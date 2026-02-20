package main

import "fmt"

// Fungsi rekursif untuk menghitung jumlah dari 1 sampai n
func sum(n int) int {
	// menambahkan angka secara rekursif
	// input n asumsi bilangan positif
	// output: 1 + 2 + ... + n
	if n <= 0 {
		return 0 // kondisi basis
	}
	return n + sum(n-1) // rekursif memanggil sub masalah reduksi
}

// Fungsi untuk mencetak angka dari x sampai 9
func cetak(x int) {
	// Memeriksa apakah x lebih kecil atau sama dengan 9
	if x <= 9 {
		// Mencetak angka x
		fmt.Print(x)
		// Memanggil fungsi cetak untuk angka berikutnya
		cetak(x + 1)
	}
}

func main() {
	// Menampilkan hasil dari sum
	fmt.Println(sum(5))

	// Mencetak angka dari 0 sampai 9
	fmt.Println(" ")
	cetak(0)
}
