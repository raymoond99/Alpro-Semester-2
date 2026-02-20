package main

import "fmt"

func main() {
	var nama string
	ok(&nama)
	fmt.Printf(nama)
}

func ok(nama *string) {
	fmt.Printf("Aku siapa? : ")
	fmt.Scan(nama)
}
