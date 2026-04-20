package main

import (
	"fmt"
	"time"
)

func main() {
	sizes := []int{100, 500, 1000, 2000, 5000}

	fmt.Println("| n | Время выполнения |")
	fmt.Println("|---|------------------|")

	for _, n := range sizes {
		duration := MeasureTime(TableMultiply, n)
		fmt.Printf("| %d | %v |\n", n, duration)
	}
}

func TableMultiply(n int) {
	for i := 1; i <= n; i++ {
		for j := 1; j <= n; j++ {
			_ = i * j
		}
	}
}

func MeasureTime(fn func(int), n int) time.Duration {
	start := time.Now()
	fn(n)
	duration := time.Since(start)
	return duration
}
