package main

import (
	"fmt"
	"math/rand"
	"time"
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

func kocokKartu(d *Dominoes) {
	rand.Seed(time.Now().UnixNano())
	for i := range d.Kartu {
		j := rand.Intn(i + 1)
		d.Kartu[i], d.Kartu[j] = d.Kartu[j], d.Kartu[i]
	}
}

func ambilKartu(d *Dominoes) Domino {
	if d.Tersisa == 0 {
		return Domino{-1, -1, false}
	}
	d.Tersisa--
	return d.Kartu[d.Tersisa]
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
	d := buatSet()
	kocokKartu(&d)

	for i := 0; i < 5; i++ {
		k := ambilKartu(&d)
		fmt.Printf("[%d|%d] Nilai: %d Balak: %v\n", k.Kiri, k.Kanan, nilaiKartu(k), k.Balak)
	}
}
