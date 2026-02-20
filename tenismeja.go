package main

import "fmt"

func hitungPersentase(menang, total int) int {
	if total == 0 {
		return 0
	}
	return (menang * 100) / total
}

func main() {
	var menang, total float64
	fmt.Scan(&menang, &total)

	hasil := (menang / total) * 100
	fmt.Printf("%.2f\n", hasil)
}
