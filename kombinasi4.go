package main

import "fmt"

func hitungFaktorial(hasil *int, m int) {
	*hasil = 1
	for i := 1; i <= m; i++ {
		*hasil = *hasil * i
	}
}
func hitungPermutasi(n, r int) {
	var hasila, hasilb int
	hitungFaktorial(&hasila, n)
	hitungFaktorial(&hasilb, n-r)
	cetak := hasila / hasilb
	fmt.Printf("%d ", cetak)
}
func hitungKombinasi(n, r int) {
	var hasila, hasilb1, hasilb2 int
	hitungFaktorial(&hasila, n)
	hitungFaktorial(&hasilb1, n-r)
	hitungFaktorial(&hasilb2, r)
	cetak := hasila / (hasilb1 * hasilb2)
	fmt.Println(cetak)
}
func main() {
	var a, b, c, d int
	fmt.Scan(&a, &b, &c, &d)

	if a >= c {
		hitungPermutasi(a, c)
		hitungKombinasi(a, c)
	} else {
		hitungPermutasi(c, a)
		hitungKombinasi(c, a)
	}
	if b >= d {
		hitungPermutasi(b, d)
		hitungKombinasi(b, d)
	} else {
		hitungPermutasi(d, b)
		hitungKombinasi(d, b)
	}
}
