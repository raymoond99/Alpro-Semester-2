package main

import "fmt"

type Persegi struct {
	panjang float64
	lebar   float64
	luas    float64
}

func hitungLuas(p Persegi) float64 {
	return p.panjang * p.lebar
}

func main() {
	var p1 Persegi
	p1.panjang = 8.2
	p1.lebar = 9.2

	fmt.Printf("%.2f", hitungLuas(p1))
}
