package main

import "fmt"

func main() {
	var x int
	if _, err := fmt.Scan(&x); err != nil {
		return
	}

	max, min, sum, n := x, x, x, 1
	prev := x

	for {
		var y int
		if _, err := fmt.Scan(&y); err != nil {
			break
		}
		if y == prev {
			break
		}
		if y > max {
			max = y
		}
		if y < min {
			min = y
		}
		sum += y
		n++
		prev = y
	}

	fmt.Printf("%d %d %.2f\n", max, min, float64(sum)/float64(n))
}