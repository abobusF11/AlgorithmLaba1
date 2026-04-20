package main

import (
	"fmt"
	"math/rand"
	"sort"
	"testing"
)

func main() {
	sizes := []int{100, 1000, 5000, 10000, 10000000}

	for _, v := range sizes {
		arr := GenerateArray(v)
		target := -1 // худший случай: элемента нет
		result := BinarySearch(arr, target)

		fmt.Printf("| %d | %d |\n", v, result)
	}
}

func BinarySearch(arr []int, target int) int {
	l := 0
	r := len(arr) - 1
	iterations := 0

	for l <= r {
		iterations++
		mid := (l + r) / 2

		if arr[mid] == target {
			return mid
		} else if arr[mid] > target {
			r = mid - 1
		} else {
			l = mid + 1
		}
	}

	return iterations
}

func GenerateArray(lenArray int) []int {
	r := rand.New(rand.NewSource(42))
	arr := make([]int, lenArray)

	for i := 0; i < lenArray; i++ {
		arr[i] = r.Intn(10000)
	}

	sort.Ints(arr)
	return arr
}

func BenchmarkBinarySearch(b *testing.B) {
	sizes := []int{100, 1000, 5000, 10000, 10000000}

	for _, n := range sizes {
		base := GenerateArray(n)
		target := -1 // худший случай: элемента нет

		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			b.ReportAllocs()

			for i := 0; i < b.N; i++ {
				_ = BinarySearch(base, target)
			}
		})
	}
}

// func MeasureTime(fn func([]int, int) int, arr []int, target int) (time.Duration, int) {
// 	start := time.Now()
// 	res := fn(arr, target)
// 	duration := time.Since(start)
// 	return duration, res
// }
