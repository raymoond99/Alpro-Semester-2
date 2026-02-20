package main

import "fmt"

const nProv = 34

type NamaProvinsi [nProv]string
type PopulasiProvinsi [nProv]int
type TumbuhProvinsi [nProv]float64

func main() {
	var nama NamaProvinsi
	var pop PopulasiProvinsi
	var tumbuh TumbuhProvinsi
	var namaCari string

	// Input semua data
	InputData(&nama, &pop, &tumbuh)

	// Input nama provinsi yang mau dicari indeksnya
	fmt.Scan(&namaCari)

	// 1. Tampilkan provinsi dengan pertumbuhan tercepat
	idxTercepat := ProvinsiTercepat(tumbuh)
	fmt.Println(nama[idxTercepat])

	// 2. Tampilkan indeks provinsi yang dicari
	idxCari := IndeksProvinsi(nama, namaCari)
	fmt.Println(idxCari)

	// 3. Tampilkan prediksi penduduk provinsi yang tumbuh > 2%
	Prediksi(nama, pop, tumbuh)
}

// Procedure untuk input data
func InputData(nama *NamaProvinsi, pop *PopulasiProvinsi, tumbuh *TumbuhProvinsi) {
	for i := 0; i < nProv; i++ {
		fmt.Scan(&(*nama)[i], &(*pop)[i], &(*tumbuh)[i])
	}
}

// Function cari provinsi dengan pertumbuhan tercepat
func ProvinsiTercepat(tumbuh TumbuhProvinsi) int {
	idx := 0
	for i := 1; i < nProv; i++ {
		if tumbuh[i] > tumbuh[idx] {
			idx = i
		}
	}
	return idx
}

// Procedure untuk prediksi populasi tahun depan (kalau tumbuh > 2%)
func Prediksi(nama NamaProvinsi, pop PopulasiProvinsi, tumbuh TumbuhProvinsi) {
	for i := 0; i < nProv; i++ {
		if tumbuh[i] > 2 {
			prediksi := float64(pop[i]) * (1 + tumbuh[i]/100)
			fmt.Println(nama[i], int(prediksi))
		}
	}
}

// Function cari indeks provinsi berdasarkan nama
func IndeksProvinsi(nama NamaProvinsi, cari string) int {
	for i := 0; i < nProv; i++ {
		if nama[i] == cari {
			return i
		}
	}
	return -1
}
