package main

import "fmt"

func main() {
	var n int
	fmt.Scan(&n)

	var total float64
	for i := 0; i < n; i++ {
		var suhu float64
		fmt.Scan(&suhu)
		total += suhu
	}

	rata := total / float64(n)
	fmt.Println(rata)

	if rata < 18 {
		fmt.Println("Suhu terlalu dingin")
	} else if rata > 30 {
		fmt.Println("Suhu terlalu panas")
	} else {
		fmt.Println("Suhu normal")
	}
}
