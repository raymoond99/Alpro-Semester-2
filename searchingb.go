package main

import "fmt"

func main() {
	var x int
	suara := [21]int{}
	total, sah := 0, 0
	for {
		fmt.Scan(&x)
		if x == 0 {
			break
		}
		total++
		if x >= 1 && x <= 20 {
			suara[x]++
			sah++
		}
	}
	fmt.Println("Suara masuk:", total)
	fmt.Println("Suara sah:", sah)
	k1, k2 := 0, 0
	for i := 1; i <= 20; i++ {
		if suara[i] > suara[k1] || (suara[i] == suara[k1] &&
			i < k1) {
			k2 = k1
			k1 = i
		} else if (suara[i] > suara[k2] || (suara[i] ==
			suara[k2] && i < k2)) && i != k1 {
			k2 = i
		}
	}
	fmt.Println("Wakil ketua:", k2)
}
