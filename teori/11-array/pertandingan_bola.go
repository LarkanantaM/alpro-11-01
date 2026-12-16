package main

import "fmt"

func inputData() []int {
	var t []int
	var gol int
	for {
		fmt.Scan(&gol)
		if gol < 0 {
			break
		}
		t = append(t, gol)
	}
	return t
}

func rataan(t []int) float64 {
	if len(t) == 0 {
		return 0
	}
	jumlah := 0
	for _, v := range t {
		jumlah += v
	}
	return float64(jumlah) / float64(len(t))
}

func main() {
	tim1 := inputData()
	tim2 := inputData()
	fmt.Println(rataan(tim1))
	fmt.Println(rataan(tim2))
}