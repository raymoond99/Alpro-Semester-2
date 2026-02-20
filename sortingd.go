package main

import "fmt"

func main() {
	var a []int
	var x int
	// Baca input sampai negatif
	for {
		fmt.Scan(&x)
		if x < 0 {
			break
		}
		a = append(a, x)
	}
	// Insertion sort
	for i := 1; i < len(a); i++ {
		j := i
		for j > 0 && a[j] < a[j-1] {
			a[j], a[j-1] = a[j-1], a[j]
			j--
		}
	}
	// Cetak data
	for _, v := range a {
		fmt.Print(v, " ")
	}
	fmt.Println()
	// Cek jarak
	if len(a) < 2 {
		fmt.Println("Data berjarak tidak tetap")
		return
	}
	diff := a[1] - a[0]
	ok := true
	for i := 2; i < len(a); i++ {
		if a[i]-a[i-1] != diff {
			ok = false
			break
		}
	}
	if ok {
		fmt.Println("Data berjarak", diff)
	} else {
		fmt.Println("Data berjarak tidak tetap")
	}
}
