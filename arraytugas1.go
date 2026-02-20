package main

import (
	"fmt"
	"math"
)

// Fungsi untuk menghitung jarak antara dua titik
func jarak(x1, y1, x2, y2 int) float64 {
	dx := float64(x1 - x2)
	dy := float64(y1 - y2)
	return math.Sqrt(dx*dx + dy*dy)
}

func main() {
	// Masukkan data untuk lingkaran 1
	var x1, y1, r1 int
	fmt.Scan(&x1, &y1, &r1)

	// Masukkan data untuk lingkaran 2
	var x2, y2, r2 int
	fmt.Scan(&x2, &y2, &r2)

	// Masukkan data titik
	var xt, yt int
	fmt.Scan(&xt, &yt)

	// Hitung jarak titik ke masing-masing lingkaran
	jarak1 := jarak(x1, y1, xt, yt)
	jarak2 := jarak(x2, y2, xt, yt)

	// Cek apakah titik di dalam lingkaran
	dalam1 := jarak1 <= float64(r1)
	dalam2 := jarak2 <= float64(r2)

	// Output hasil
	if dalam1 && dalam2 {
		fmt.Println("Titik di dalam lingkaran 1 dan 2")
	} else if dalam1 {
		fmt.Println("Titik di dalam lingkaran 1")
	} else if dalam2 {
		fmt.Println("Titik di dalam lingkaran 2")
	} else {
		fmt.Println("Titik di luar lingkaran 1 dan 2")
	}
}
