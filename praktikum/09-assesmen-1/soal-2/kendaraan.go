package main

import "fmt"

func main() {
	var m, k, t int
	var s string

	for {
		if _, err := fmt.Scan(&s); err != nil {
			break
		}
		if s == "M" {
			m++
		} else if s == "K" {
			k++
		} else if s == "T" {
			t++
		} else {
			break
		}
	}

	fmt.Printf("Tipe M = %d\n", m)
	fmt.Printf("Tipe K = %d\n", k)
	fmt.Printf("Tipe T = %d\n", t)
}