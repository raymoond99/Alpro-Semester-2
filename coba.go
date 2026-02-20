package main

import "fmt"

func TahunKabisat(year int) bool {
	return year%400 == 0 || (year%4 == 0 && year%100 != 0)
}

func main() {
	var year int
	fmt.Print("Tahun: ")
	fmt.Scan(&year)
	fmt.Println("Kabisat:", TahunKabisat(year))
}
