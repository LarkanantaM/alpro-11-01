package main

import "fmt"

const nMax = 1000
type Tabint [nMax]int

func main() {
	data := Tabint{18, 7, 25, 7, 12, 31}
	n := 6
	aktif := data[:n]
	
	fmt.Println("jumlah data pada variable aktif adalah : ", len(aktif))
	fmt.Println("data pada variable aktif adalah : ", aktif)
	fmt.Println("data pada index ke 2 adaalh : ", aktif[len(aktif)-7])
}