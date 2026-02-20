package main

import "fmt"

func main() {
	var kantong1, kantong2 float64
	cek := false
	for kantong1 >= 0 && kantong2 >= 0 && kantong1+kantong2 <= 150 {
		fmt.Print("Masukkan berat belanjaan di kedua kantong: ")
		fmt.Scan(&kantong1, &kantong2)
		if kantong1 < 0 || kantong2 < 0 || kantong1+kantong2 >= 150 {
			break
		}
		cek = kantong1-kantong2 >= 9 || kantong2-kantong1 >= 9
		fmt.Printf("Sepeda motor pak Andi akan oleng: %t\n", cek)
	}
	fmt.Print("Proses selesai.")
}
