package main

import (
	"fmt"
)

type Domino struct {
	Kiri  int
	Kanan int
	Balak bool
}

type Dominoes struct {
	Kartu   [28]Domino
	Tersisa int
}

func buatSet() Dominoes {
	var d Dominoes
	n := 0
	for i := 0; i <= 6; i++ {
		for j := i; j <= 6; j++ {
			d.Kartu[n] = Domino{i, j, i == j}
			n++
		}
	}
	d.Tersisa = 28
	return d
}

func ambilKartuManual() Domino {
	var kiri, kanan int
	fmt.Print("Masukkan sisi kiri: ")
	fmt.Scan(&kiri)
	fmt.Print("Masukkan sisi kanan: ")
	fmt.Scan(&kanan)

	return Domino{
		Kiri:  kiri,
		Kanan: kanan,
		Balak: kiri == kanan,
	}
}

func gambarKartu(k Domino, sisi int) int {
	if sisi == 0 {
		return k.Kiri
	}
	return k.Kanan
}

func nilaiKartu(k Domino) int {
	return k.Kiri + k.Kanan
}

func main() {
	var dominoPilihan [5]Domino

	fmt.Println("Masukkan 5 kartu domino:")
	for i := 0; i < 5; i++ {
		fmt.Printf("Kartu ke-%d\n", i+1)
		dominoPilihan[i] = ambilKartuManual()
	}

	fmt.Println("\nKartu yang dimasukkan:")
	for i, k := range dominoPilihan {
		fmt.Printf("Kartu %d: [%d|%d] Nilai: %d Balak: %v\n",
			i+1, k.Kiri, k.Kanan, nilaiKartu(k), k.Balak)
	}
}
