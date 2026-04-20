package main

import (
	"fmt"
	"math/rand"
	"testing"
)

func main() {
	sizes := []int{100, 1000, 5000, 10000, 100000}

	for _, v := range sizes {
		arr := GenerateArray(v)
		target := -1

		found := IsInArray(target, arr)

		fmt.Printf("| %d | %t |\n", v, found)
	}
}

func IsInArray(target int, arr []int) bool {
	for _, v := range arr {
		if v == target {
			return true
		}
	}
	return false
}

func GenerateArray(lenArray int) []int {
	r := rand.New(rand.NewSource(42))

	arr := make([]int, lenArray)

	for i := 0; i < lenArray; i++ {
		arr[i] = r.Intn(10000)
	}

	return arr
}

func BenchmarkIsInArray(b *testing.B) {
	sizes := []int{100, 1000, 5000, 10000, 1000000}

	for _, n := range sizes {
		base := GenerateArray(n)
		target := -1 // худший случай

		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			b.ReportAllocs()

			for i := 0; i < b.N; i++ {
				_ = IsInArray(target, base)
			}
		})
	}
}
