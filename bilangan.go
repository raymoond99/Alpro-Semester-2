// package main

// import "fmt"

// func main() {
// 	var b int
// 	fmt.Print("Bilangan: ")
// 	fmt.Scan(&b)

//		fmt.Print("Faktor:")
//		for i := 1; i <= b; i++ {
//			if b%i == 0 {
//				fmt.Print(" ", i)
//			}
//		}
//		fmt.Println()
//	}
package main

import (
	"fmt"
)

func main() {
	var b, faktor int
	fmt.Print("Bilangan: ")
	fmt.Scan(&b)

	fmt.Print("Faktor: ")
	for i := 1; i <= b; i++ {
		if b%i == 0 {
			fmt.Print(i, " ")
			faktor++
		}
	}
	fmt.Println()

	fmt.Println("Prima:", faktor == 2)
}
