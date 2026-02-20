package main

import (
	"fmt"
	"math"
)

func main() {
	var n int
	fmt.Print("Masukkan jumlah elemen: ")
	fmt.Scan(&n)

	// Buat array
	data := make([]int, n)

	// Input data
	fmt.Println("Masukkan elemen satu per satu:")
	for i := 0; i < n; i++ {
		fmt.Printf("Data ke-%d: ", i)
		fmt.Scan(&data[i])
	}

	// Tampilkan isi array
	fmt.Println("Isi array:")
	for i := 0; i < n; i++ {
		fmt.Print(data[i], " ")
	}
	fmt.Println()

	// Tampilkan elemen dengan indeks ganjil
	fmt.Println("Elemen di indeks ganjil:")
	for i := 1; i < n; i += 2 {
		fmt.Print(data[i], " ")
	}
	fmt.Println()

	// Tampilkan elemen dengan indeks genap
	fmt.Println("Elemen di indeks genap:")
	for i := 0; i < n; i += 2 {
		fmt.Print(data[i], " ")
	}
	fmt.Println()

	// Tampilkan elemen di indeks kelipatan x
	var x int
	fmt.Print("Masukkan nilai x: ")
	fmt.Scan(&x)
	fmt.Println("Elemen pada indeks kelipatan x:")
	for i := 0; i < n; i++ {
		if i%x == 0 {
			fmt.Print(data[i], " ")
		}
	}
	fmt.Println()

	// Hapus elemen pada indeks tertentu (tanpa pakai append)
	var hapus int
	fmt.Print("Masukkan indeks yang ingin dihapus: ")
	fmt.Scan(&hapus)

	// Geser elemen ke kiri mulai dari indeks yang dihapus
	for i := hapus; i < n-1; i++ {
		data[i] = data[i+1]
	}
	n-- // Kurangi jumlah elemen

	// Tampilkan isi array setelah dihapus
	fmt.Println("Isi array setelah penghapusan:")
	for i := 0; i < n; i++ {
		fmt.Print(data[i], " ")
	}
	fmt.Println()

	// Hitung rata-rata
	total := 0
	for i := 0; i < n; i++ {
		total += data[i]
	}
	rata := float64(total) / float64(n)
	fmt.Println("Rata-rata:", rata)

	// Hitung simpangan baku
	var jumlahSelisih float64
	for i := 0; i < n; i++ {
		selisih := float64(data[i]) - rata
		jumlahSelisih += selisih * selisih
	}
	simpangan := math.Sqrt(jumlahSelisih / float64(n))
	fmt.Println("Simpangan baku:", simpangan)

	// Hitung frekuensi kemunculan angka tertentu
	var cari int
	fmt.Print("Masukkan angka yang dicari frekuensinya: ")
	fmt.Scan(&cari)

	frekuensi := 0
	for i := 0; i < n; i++ {
		if data[i] == cari {
			frekuensi++
		}
	}
	fmt.Println("Frekuensi an", cari, ":", frekuensi)
}
