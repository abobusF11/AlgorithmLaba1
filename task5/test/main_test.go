package main

import (
	"fmt"
	"math/rand"
	"testing"
)

func QuickSort(arr []int) []int {
	if len(arr) < 2 {
		return arr
	}

	pivot := arr[len(arr)/2]
	var left, middle, right []int

	for _, v := range arr {
		if v < pivot {
			left = append(left, v)
		} else if v == pivot {
			middle = append(middle, v)
		} else {
			right = append(right, v)
		}
	}

	result := append(append(QuickSort(left), middle...), QuickSort(right)...)
	return result
}

func clone(a []int) []int {
	b := make([]int, len(a))
	copy(b, a)
	return b
}

func GenerateRandomArray(n int) []int {
	r := rand.New(rand.NewSource(42))

	arr := make([]int, n)
	for i := 0; i < n; i++ {
		arr[i] = r.Intn(100000)
	}

	return arr
}

func BenchmarkQuickSort(b *testing.B) {
	sizes := []int{
		100,
		1000,
		10000,
		100000,
	}

	for _, n := range sizes {
		base := GenerateRandomArray(n)

		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			b.ReportAllocs()

			for i := 0; i < b.N; i++ {
				data := clone(base)
				QuickSort(data)
			}
		})
	}
}
