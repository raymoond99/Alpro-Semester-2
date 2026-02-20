package main

import "fmt"

func main() {
	data := []int{9, 21, 4, 13, 29, 24, 5, 48, 33, 37, 4, 17, 20, 40}

	maksimum := data[0] // mulai dari elemen pertama
	minimum := data[0]

	for _, nilai := range data {
		if nilai > maksimum {
			maksimum = nilai
		}
		if nilai < minimum {
			minimum = nilai
		}
	}

	fmt.Println("Nilai maksimum:", maksimum)
	fmt.Println("Nilai minimum:", minimum)
}

// package main

// import "fmt"

// func main() {
// 	data := []int{9, 21, 4, 13, 29, 24, 5, 48, 33, 37, 4, 17, 20, 40}

// 	minimum := data[0] // mulai dari elemen pertama

// 	for _, nilai := range data {
// 		if nilai < minimum {
// 			minimum = nilai
// 		}
// 	}

// 	fmt.Println("Nilai minimum:", minimum)
// }
