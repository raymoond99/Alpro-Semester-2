package main

import "fmt"

// Fungsi untuk mencetak bilangan ganjil mulai dari 1 hingga n secara rekursif
func cetakGanjil(n int) {
	if n <= 0 {
		return // Kondisi basis: tidak ada bilangan yang dicetak jika n <= 0
	}
	// Panggil rekursi untuk n-1 terlebih dahulu
	cetakGanjil(n - 1)

	// Jika n adalah bilangan ganjil, cetak angka n
	if n%2 != 0 {
		fmt.Print(n, " ")
	}
}

func main() {
	var n int
	// Membaca input dari pengguna
	fmt.Print("n: ")
	fmt.Scan(&n)

	// Menampilkan barisan bilangan ganjil dari 1 hingga n
	fmt.Println(" ")
	cetakGanjil(n)
}
