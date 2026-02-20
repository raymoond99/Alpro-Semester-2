package main

import "fmt"

func main() {
	var idx = 2
	// var angka= [5] int(1,2,3,4,5)
	var angka [5]int //kapasitas
	fmt.Println(angka)
	angka[0] = 1 //index
	angka[1] = 2
	angka[2] = 3
	angka[3] = 4
	angka[4] = 5
	fmt.Println(angka)
	fmt.Println(angka[2])
	fmt.Println(angka[idx])
}
