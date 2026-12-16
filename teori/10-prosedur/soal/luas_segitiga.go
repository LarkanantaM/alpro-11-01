//menghitung luas segitiga
//mengunakan pendekatan prosedur
//rumus luas segitiga = 1/2 * alas * tinggi

package main

import "fmt"

func luasSegitiga(alas, tinggi float64) {
	var luas float64
	luas = 0.5 * alas * tinggi
	fmt.Println("Luas segitiga adalah", luas)
}

func main() {
	var alas, tinggi float64
	fmt.Print("Masukkan alas segitiga: ")
	fmt.Scanln(&alas)
	fmt.Print("Masukkan tinggi segitiga: ")
	fmt.Scanln(&tinggi)
	luasSegitiga(alas, tinggi)
}