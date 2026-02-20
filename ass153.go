package main

import "fmt"

const NMAX = 1000000

type partai struct {
	nama  int
	suara int
}

type tabPartai [NMAX]partai

// Fungsi mencari posisi partai berdasarkan nama
func posisi(t tabPartai, n, nama int) int {
	for i := 0; i < n; i++ {
		if t[i].nama == nama {
			return i
		}
	}
	return -1
}

func main() {
	var p tabPartai
	var n, inputNama int

	// Input suara hingga sentinel -1
	for {
		fmt.Scan(&inputNama)
		if inputNama == -1 {
			break
		}
		idx := posisi(p, n, inputNama)
		if idx == -1 {
			p[n].nama = inputNama
			p[n].suara = 1
			n++
		} else {
			p[idx].suara++
		}
	}

	// Insertion sort descending berdasarkan jumlah suara
	for i := 1; i < n; i++ {
		temp := p[i]
		j := i - 1
		for j >= 0 && p[j].suara < temp.suara {
			p[j+1] = p[j]
			j--
		}
		p[j+1] = temp
	}

	// Output hasil: nama(suara)
	for i := 0; i < n; i++ {
		fmt.Printf("%d(%d)", p[i].nama, p[i].suara)
		if i != n-1 {
			fmt.Print(" ")
		}
	}
	fmt.Println()
}
