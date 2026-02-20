package main

import "fmt"

func insertionSortDescending(arr []string) (int, []string) {
	shift := 0
	for i := 1; i < len(arr); i++ {
		key := arr[i]
		j := i - 1

		for j >= 0 && arr[j] < key {
			arr[j+1] = arr[j]
			j--
			shift++
		}
		arr[j+1] = key
	}
	return shift, arr
}

func main() {
	var n int
	fmt.Scan(&n)

	arr := make([]string, n)
	for i := 0; i < n; i++ {
		fmt.Scan(&arr[i])
	}

	shift, sorted := insertionSortDescending(arr)

	fmt.Println("Shift:", shift)
	fmt.Print("[")
	for i, word := range sorted {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Print(word)
	}
	fmt.Println("]")
}
