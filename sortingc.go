package main

import "fmt"

func main() {
	var data []int
	var x int
	for {
		fmt.Scan(&x)
		if x == -5313 {
			break
		}
		if x == 0 {
			// Insertion sort
			for i := 1; i < len(data); i++ {
				k := data[i]
				j := i - 1
				for j >= 0 && data[j] > k {
					data[j+1] = data[j]
					j--
				}
				data[j+1] = k
			}
			n := len(data)
			if n%2 == 1 {
				fmt.Println(data[n/2])
			} else {
				fmt.Println((data[n/2-1] + data[n/2]) / 2)
			}
		} else {
			data = append(data, x)
		}
	}
}
