package main

import "fmt"

func luasSegi3( N int, hasil *float64[]) {
	for i:=0; i<N; i++ {
		var p, t int
		fmt.Scan(&p, &t)
		*hasil[i]=0,5*p*t
	}
}

func main(){
	
}