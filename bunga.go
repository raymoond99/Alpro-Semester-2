package main

import "fmt"

func main() {
	var bunga, pita string
	jumlahBunga := 0
	berhenti := false

	for !berhenti {
		fmt.Printf("Bunga %d: ", jumlahBunga+1)
		fmt.Scan(&bunga)
		if bunga == "SELESAI" {
			berhenti = true
		} else {
			pita += bunga + " - "
			jumlahBunga++
		}
	}

	fmt.Println("Pita:", pita)
	fmt.Println("Bunga:", jumlahBunga)
}
