package main

import "fmt"

// Fungsi untuk menghitung 2^n secara rekursif
func pangkatDua(n int) int {
	if n == 0 {
		return 1 // 2^0 = 1
	}
	return 2 * pangkatDua(n-1) // Rekursif: 2^n = 2 * 2^(n-1)
}

func main() {
	var n int
	// Membaca input dari pengguna
	fmt.Print("n: ")
	fmt.Scan(&)

	// Menampilkan hasil perhitungan 2^n
	fmt.Println(pangkatDua(n))
}
