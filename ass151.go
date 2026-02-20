package main

import "fmt"

const NMAX = 1000

type arrInt [NMAX]int

func sorting(T *arrInt, n int) {
	// Selection sort ascending
	for i := 0; i < n-1; i++ {
		minIdx := i
		for j := i + 1; j < n; j++ {
			if T[j] < T[minIdx] {
				minIdx = j
			}
		}
		T[i], T[minIdx] = T[minIdx], T[i]
	}
}

func median(T arrInt, n int) float64 {
	if n%2 == 1 {
		return float64(T[n/2])
	}
	return float64(T[n/2-1]+T[n/2]) / 2.0
}

func main() {
	var data arrInt
	var n, x int

	for {
		fmt.Scan(&x)
		if x == -5313541 {
			break
		} else if x == 0 {
			if n == 0 {
				fmt.Println("Data kosong")
			} else {
				sorting(&data, n)
				fmt.Printf("%.1f\n", median(data, n))
			}
		} else {
			data[n] = x
			n++
		}
	}
}
