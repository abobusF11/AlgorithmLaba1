package main

import (
	"fmt"
	"math/rand"
	"testing"
)

func main() {
	sizes := []int{100, 1000, 5000, 10000, 10000000}

	for _, v := range sizes {
		arr := GenerateArray(v)
		result := SecondMaxInArr(arr)

		fmt.Printf("| %d | %d |\n", v, result)
	}
}

func SecondMaxInArr(arr []int) int {
	if len(arr) < 2 {
		return arr[0]
	}

	max1 := arr[0]
	max2 := arr[0]

	for _, v := range arr {
		if v > max1 {
			max2 = max1
			max1 = v
		} else if v > max2 && v < max1 {
			max2 = v
		} else if max1 == max2 && v < max1 {
			max2 = v
		}
	}

	return max2
}

func GenerateArray(lenArray int) []int {
	r := rand.New(rand.NewSource(42))

	arr := make([]int, lenArray)

	for i := 0; i < lenArray; i++ {
		arr[i] = r.Intn(10000)
	}

	return arr
}

func BenchmarkSecondMaxInArr(b *testing.B) {
	sizes := []int{100, 1000, 5000, 10000, 1000000}

	for _, n := range sizes {
		base := GenerateArray(n)

		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			b.ReportAllocs()

			for i := 0; i < b.N; i++ {
				_ = SecondMaxInArr(base)
			}
		})
	}
}

// func MeasureTime(fn func([]int) int, arr []int) (time.Duration, int) {
// 	start := time.Now()
// 	res := fn(arr)
// 	duration := time.Since(start)
// 	return duration, res
// }
