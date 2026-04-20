package main

import (
	"fmt"
	"testing"
)

func main() {
	sizes := []int{100, 1000, 5000, 10000, 100000}

	for _, v := range sizes {
		TableMultiply(v)
		fmt.Printf("| %d | completed |\n", v)
	}
}

func TableMultiply(n int) {
	for i := 1; i <= n; i++ {
		for j := 1; j <= n; j++ {
			_ = i * j
		}
	}
}

func BenchmarkTableMultiply(b *testing.B) {
	sizes := []int{100, 1000, 5000, 10000, 100000}

	for _, n := range sizes {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			b.ReportAllocs()

			for i := 0; i < b.N; i++ {
				TableMultiply(n)
			}
		})
	}
}
