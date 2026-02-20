package main

import (
	"fmt"
)

const MAX = 7910

type Buku struct {
	idBuku   string
	judul    string
	penulis  string
	penerbit string
	tahun    int
	rating   int
}

func inputDataBuku(D *[MAX]Buku, n *int) {
	fmt.Scan(n)
	for i := 0; i < *n; i++ {
		fmt.Scan(&D[i].idBuku, &D[i].judul, &D[i].penulis, &D[i].penerbit, &D[i].tahun, &D[i].rating)
	}
}

func cariBukuFavorit(D *[MAX]Buku, n int) int {
	maxRating := D[0].rating
	idx := 0
	for i := 1; i < n; i++ {
		if D[i].rating > maxRating {
			maxRating = D[i].rating
			idx = i
		}
	}
	return idx
}

func hitungJudulDenganRating(D *[MAX]Buku, n, r int) int {
	jumlah := 0
	for i := 0; i < n; i++ {
		if D[i].rating == r {
			jumlah++
		}
	}
	return jumlah
}

func cetakBukuDenganRating(D *[MAX]Buku, n, r int) {
	for i := 0; i < n; i++ {
		if D[i].rating == r {
			fmt.Println(D[i].idBuku, D[i].judul, D[i].penulis, D[i].penerbit, D[i].tahun, D[i].rating)
		}
	}
}

func main() {
	var D [MAX]Buku
	var n, r int

	inputDataBuku(&D, &n)
	fmt.Scan(&r)

	idxFavorit := cariBukuFavorit(&D, n)
	fmt.Println(D[idxFavorit].idBuku, D[idxFavorit].judul, D[idxFavorit].penulis, D[idxFavorit].penerbit, D[idxFavorit].tahun, D[idxFavorit].rating)

	jumlahJudul := hitungJudulDenganRating(&D, n, r)
	fmt.Println(jumlahJudul)

	cetakBukuDenganRating(&D, n, r)
}
