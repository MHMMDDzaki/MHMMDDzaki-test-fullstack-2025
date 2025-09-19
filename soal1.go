package main

import (
	"fmt"
	"math"
)

func f(n int) int {
	factor := 1
	for i := 2; i <= n; i++ {
		factor *= i
	}
	twoPowerN := math.Pow(2, float64(n))
	return int(math.Ceil(float64(factor) / twoPowerN))
}

func main() {
	fmt.Println(f(4))
	fmt.Println("Tekan ENTER untuk keluar...")
 fmt.Scanln()
}