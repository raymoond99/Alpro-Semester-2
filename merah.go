package main

import "fmt"

func main() {
	var w1, w2, w3, w4 string
	cek := true
	for i := 1; i <= 5; i++ {
		fmt.Printf("Percobaan %d: ", i)
		fmt.Scan(&w1, &w2, &w3, &w4)
		if w1 == "merah" && w2 == "kuning" && w3 == "hijau" && w4 == "ungu" {
			if cek == true {
				cek = true
			} else {
				cek = cek
			}
		} else {
			cek = false
		}
	}
	fmt.Printf("BERHASIL: %t", cek)
}
