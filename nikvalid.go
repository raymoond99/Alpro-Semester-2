package main

import "fmt"

func cekNIK(nik int64) string {
	if nik >= 1000000000000000 && nik <= 9999999999999999 {
		return "NIK Valid"
	}
	return "NIK Tidak Valid"
}

func main() {
	var nik int64
	fmt.Scan(&nik)
	fmt.Println(cekNIK(nik))
}
