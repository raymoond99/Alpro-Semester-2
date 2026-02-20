package main

import "fmt"

func factorial(x int) int {
	var hasil int
	hasil = 1
	for i := 1; i <= x; i++ {
		hasil *= i
	}
	return hasil
}

func permutasi(n, r int) int {
	return factorial(n) / factorial(n-r)
}

func kombinasi(n, r int) int {
	return factorial(n) / (factorial(r) * factorial(n-r))
}

func main() {
	var a, b, c, d int
	fmt.Scan(&a, &b, &c, &d)
	if a >= c {
		fmt.Printf("%d %d\n", permutasi(a, c), kombinasi(a, c))
	} else {
		fmt.Printf("%d %d\n", permutasi(c, a), kombinasi(c, a))
	}

	if b >= d {
		fmt.Printf("%d %d\n", permutasi(b, d), kombinasi(b, d))
	} else {
		fmt.Printf("%d %d\n", permutasi(d, b), kombinasi(d, b))
	}
}
