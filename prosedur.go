package main

import "fmt"

func HitungLuas(panjang int, lebar float32) {
	luas := float32(panjang) * lebar
	fmt.Printf("Luas persegi panjang dengan panjang %d dan lebar %.2f adalah %.2f\n", panjang, lebar, luas)
}

func main() {
	HitungLuas(10, 10)
}
