package main

import (
	"fmt"
	"math"
)

func main() {
	var (
		k  int
		fk float64
	)
	fk = 1
	fmt.Print("Nilai K = ")
	fmt.Scan(&k)
	for i := 0; i <= k; i++ {
		fk *= math.Pow(float64(4*i+2), 2) / (float64(4*i+1) * float64(4*i+3))
	}
	fmt.Printf("Nilai akar 2 = %.10f", fk)
}
