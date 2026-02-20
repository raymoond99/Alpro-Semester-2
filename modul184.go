package main

import (
	"fmt"
)

var (
	input string
	pos   int
)

func start(s string) {
	input = s
	pos = 0
}

func maju() {
	if pos < len(input) {
		pos++
	}
}

func eop() bool {
	return pos >= len(input) || input[pos] == '.'
}

func cc() byte {
	if pos < len(input) {
		return input[pos]
	}
	return '.'
}

func main() {
	// Contoh input
	text := "LALALAELEALAELEAL."

	start(text)

	var totalKarakter, jumlahA, jumlahLE int
	var prev byte = 0

	for !eop() {
		c := cc()
		if c != '.' {
			totalKarakter++
			if c == 'A' {
				jumlahA++
			}
			if prev == 'L' && c == 'E' {
				jumlahLE++
			}
			prev = c
		}
		maju()
	}

	fmt.Println("Jumlah karakter terbaca:", totalKarakter)
	fmt.Println("Jumlah huruf 'A':", jumlahA)

	if totalKarakter > 0 {
		frekuensi := float64(jumlahA) / float64(totalKarakter) * 100
		fmt.Printf("Frekuensi huruf 'A': %.2f%%\n", frekuensi)
	}

	fmt.Println("Jumlah pasangan 'LE':", jumlahLE)
}
