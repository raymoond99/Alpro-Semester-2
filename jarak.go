package main

import "fmt"

func lingkaran(px1, py1, r1, tx, ty int) bool {
	var (
		minx, maxx, miny, maxy int
		cx, cy                 bool
	)
	minx = px1 - r1
	maxx = px1 + r1
	miny = py1 - r1
	maxy = py1 + r1

	cx = tx >= minx && tx <= maxx
	cy = ty >= miny && ty <= maxy
	if cx == true && cy == true {
		return true
	} else {
		return false
	}
}

func main() {
	var px1, py1, r1, px2, py2, r2, tx, ty int
	fmt.Scan(&px1, &py1, &r1, &px2, &py2, &r2, &tx, &ty)

	cek1 := lingkaran(px1, py1, r1, tx, ty)
	cek2 := lingkaran(px2, py2, r2, tx, ty)

	if cek1 && cek2 == true {
		fmt.Print("Titik di dalam lingkaran 1 dan 2")
	} else if cek1 == true && cek2 == false {
		fmt.Print("Titik di dalam lingkaran 1")
	} else if cek1 == false && cek2 == true {
		fmt.Print("Titik di dalam lingkaran 2")
	} else {
		fmt.Print("Titik di luar lingkaran 1 dan 2")
	}
}
