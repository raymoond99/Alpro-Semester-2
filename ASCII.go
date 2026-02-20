package main

import "fmt"

func main(){
    var (
        a1, a2, a3, a4, a5 int
        kata string
    )
    fmt.Scan(&a1, &a2, &a3, &a4, &a5, &kata)
    fmt.Printf("%c%c%c%c%c\n%c%c%c", a1, a2, a3, a4, a5, int(kata[0])+1,int(kata[1])+1,int(kata[2])+1)
}
