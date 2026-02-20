package main

import "fmt"

// Tipe data bahan baku
type BahanBaku struct {
	nama       string
	jumlah     int
	harga      int
	totalHarga int
}

func main() {
	const maksData = 20
	var data [maksData]BahanBaku
	var n int

	// Input jumlah jenis bahan baku
	fmt.Scan(&n)

	// Input data bahan baku
	for i := 0; i < n; i++ {
		fmt.Scan(&data[i].nama, &data[i].jumlah, &data[i].harga)
		data[i].totalHarga = data[i].jumlah * data[i].harga
	}

	// Hitung total pengeluaran dan cari bahan baku termahal
	totalPengeluaran := 0
	indexTermahal := 0

	for i := 0; i < n; i++ {
		totalPengeluaran += data[i].totalHarga
		if data[i].totalHarga > data[indexTermahal].totalHarga {
			indexTermahal = i
		}
	}

	// Output hasil
	fmt.Println("Total harga pembelian seluruh bahan baku:", totalPengeluaran)
	fmt.Printf("Bahan baku termahal: %s dengan total harga pembelian %d\n",
		data[indexTermahal].nama, data[indexTermahal].totalHarga)
}
