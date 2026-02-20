package main

import "fmt"

// Konstanta untuk nilai pi
const pi = 3.14

// Fungsi untuk menghitung volume tabung
func volume(r, t float64) float64 {
	return pi * r * r * t
}

// Fungsi untuk menghitung massa zat cair berdasarkan densitasnya
func massa(r, t, densitas float64) float64 {
	return volume(r, t) * densitas
}

// Fungsi untuk menampilkan hasil perbandingan massa
func display(m1, m2 float64) {
	if m1 == m2 {
		fmt.Println("Balance")
	} else if m1 > m2 {
		fmt.Printf("Kiri lebih berat selisih %.2f\n", m1-m2)
	} else {
		fmt.Printf("Kanan lebih berat selisih %.2f\n", m2-m1)
	}
}

func main() {
	var r, t1, t2, d1, d2 float64

	// Input jari-jari tabung
	fmt.Print("Masukkan jari-jari tabung: ")
	fmt.Scan(&r)

	// Input tinggi dan densitas zat cair di kiri
	fmt.Print("Masukkan tinggi zat cair di tabung kiri: ")
	fmt.Scan(&t1)
	fmt.Print("Masukkan densitas zat cair di tabung kiri: ")
	fmt.Scan(&d1)

	// Input tinggi dan densitas zat cair di kanan
	fmt.Print("Masukkan tinggi zat cair di tabung kanan: ")
	fmt.Scan(&t2)
	fmt.Print("Masukkan densitas zat cair di tabung kanan: ")
	fmt.Scan(&d2)

	// Hitung massa zat cair
	m1 := massa(r, t1, d1)
	m2 := massa(r, t2, d2)

	// Tampilkan hasil perbandingan
	display(m1, m2)
}
