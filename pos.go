	package main

	import "fmt"

	func main() {
		var berat int
		fmt.Print("Berat parsel (gram): ")
		fmt.Scan(&berat)

		kg := berat / 1000
		gr := berat % 1000
		biaya := kg * 10000

		if kg > 10 {
			gr = 0
		} else if gr >= 500 {
			biaya += gr * 5
		} else {
			biaya += gr * 15
		}

		fmt.Printf("Detail berat: %d kg + %d gr\n", kg, gr)
		fmt.Printf("Detail biaya: Rp. %d + Rp. %d\n", kg*10000, biaya-kg*10000)
		fmt.Printf("Total biaya: Rp. %d\n", biaya)
	}
