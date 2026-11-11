package main

import "fmt"

func isNonDecreasing(n int) bool {
	prevDigit := 10
	for n > 0 {
		digit := n % 10
		if digit > prevDigit {
			return false
		}
		prevDigit = digit
		n /= 10
	}
	return true
}

func isPrime(n int) bool {
	if n < 2 {
		return false
	}
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}

func main() {
	var L, R int
	fmt.Scan(&L, &R)

	count := 0
	for i := L; i <= R; i++ {
		if isNonDecreasing(i) && isPrime(digitSum(i)) {
			count++
		}
	}
	fmt.Println(count)
}

func digitSum(n int) int {
	sum := 0
	for n > 0 {
		sum += n % 10
		n /= 10
	}
	return sum
}

