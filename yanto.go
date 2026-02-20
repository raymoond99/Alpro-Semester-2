package main

import (
	"fmt"
)

// Struct untuk menyimpan informasi produk
type Produk struct {
	Nama           string
	Harga          float64
	SkorRekomendasi int // hasil dari AI
}

// Insertion Sort berdasarkan SkorRekomendasi (descending)
func insertionSortProduk(produkList []Produk) {
	for i := 1; i < len(produkList); i++ {
		key := produkList[i]
		j := i - 1

		for j >= 0 && produkList[j].SkorRekomendasi < key.SkorRekomendasi {
			produkList[j+1] = produkList[j]
			j--
		}
		produkList[j+1] = key
	}
}

func main() {
	// Contoh produk dengan skor hasil analisis AI
	produkList := []Produk{
		{"Headphone Bluetooth", 299000, 92},
		{"Charger Fast Charging", 129000, 85},
		{"Mouse Wireless", 99000, 88},
		{"Keyboard Mechanical", 499000, 95},
		{"Smartwatch", 699000, 80},
	}

	fmt.Println("Sebelum diurutkan:")
	for _, p := range produkList {
		fmt.Printf("%s - Skor: %d - Harga: Rp%.0f\n", p.Nama, p.SkorRekomendasi, p.Harga)
	}

	insertionSortProduk(produkList)

	fmt.Println("\nRekomendasi Produk (diurutkan dari skor tertinggi):")
	for i, p := range produkList {
		fmt.Printf("%d. %s - Skor: %d - Harga: Rp%.0f\n", i+1, p.Nama, p.SkorRekomendasi, p.Harga)
	}
}
