package main

import "fmt"

const NMAX int = 1000

type tabArray [NMAX]int

func hitungMean(A tabArray, n int) float64 {
	total := 0
	for i := 0; i < n; i++ {
		total = total + A[i]
	}
	mean := float64(total) / float64(n)
	return mean
}

func insertionSort(A *tabArray, n int) {
	for i := 1; i < n; i++ {
		temp := A[i]
		j := i - 1
		for j >= 0 && A[j] > temp {
			A[j+1] = A[j]
			j = j - 1
		}
		A[j+1] = temp
	}
}

func cariMedian(A tabArray, n int) float64 {
	var median float64
	if n%2 == 1 {
		median = float64(A[n/2])
	} else {
		median = float64(A[n/2-1]+A[n/2]) / 2
	}
	return median
}

func main() {
	var A tabArray
	var n int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}

	mean := hitungMean(A, n)
	insertionSort(&A, n)
	median := cariMedian(A, n)

	fmt.Printf("Mean : %.2f\n", mean)
	fmt.Printf("Median : %.2f\n", median)
}