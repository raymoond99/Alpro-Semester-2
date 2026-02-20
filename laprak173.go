package main

import (
	"fmt"
	"math/rand"
)

func main() {
	var tetesan int
	var a, b, c, d float64
	rand.Seed(54345)
	fmt.Scan(&tetesan)
	for i := 0; i < tetesan; i++ {
		x := rand.Float64()
		y := rand.Float64()
		if x < 0.5 && y < 0.5 {
			a += 0.0001
		} else if x >= 0.5 && y < 0.5 {
			b += 0.0001
		} else if x >= 0.5 && y >= 0.5 {
			c += 0.0001
		} else {
			d += 0.0001
		}
	}
	fmt.Printf("Curah hujan daerah A: %.4f milimeter\n", a)
	fmt.Printf("Curah hujan daerah B: %.4f milimeter\n", b)
	fmt.Printf("Curah hujan daerah C: %.4f milimeter\n", c)
	fmt.Printf("Curah hujan daerah D: %.4f milimeter\n", d)
}
