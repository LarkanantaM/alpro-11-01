package main

import "fmt"

func main() {
	var n int
	fmt.Scan(&n)

	var x, min int
	fmt.Scan(&x)
	min = x

	for i := 2; i <= n; i++ {
		fmt.Scan(&x)

		if x < min {
			min = x
		}

	}
	fmt.Println(min)
}