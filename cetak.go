package main

func main() {
	println(tambah(5))
}
func tambah(x int) int {
	if x == 1 {
		return 1
	} else {
		return x + tambah(x-1)
	}
}
