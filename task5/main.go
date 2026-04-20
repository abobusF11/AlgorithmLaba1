package main

import (
	"fmt"
	"math/rand"
	"runtime"
	"time"
)

func main() {
	sizes := []int{100, 1000, 10000, 100000}

	fmt.Println("| Размер массива | Время выполнения | Использовано памяти |")
	fmt.Println("|----------------|------------------|---------------------|")

	for _, n := range sizes {
		arr := GenerateArray(n)
		duration, memUsed := MeasureResources(QuickSort, arr)

		fmt.Printf("| %d | %v | %.2f KB |\n", n, duration, float64(memUsed)/1024)
	}
}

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

func GenerateArray(n int) []int {
	r := rand.New(rand.NewSource(42))
	arr := make([]int, n)

	for i := 0; i < n; i++ {
		arr[i] = r.Intn(100000)
	}

	return arr
}

func MeasureResources(fn func([]int) []int, arr []int) (time.Duration, uint64) {
	var mBefore, mAfter runtime.MemStats

	runtime.GC()
	runtime.ReadMemStats(&mBefore)

	start := time.Now()
	_ = fn(arr)
	duration := time.Since(start)

	runtime.ReadMemStats(&mAfter)

	memUsed := mAfter.TotalAlloc - mBefore.TotalAlloc
	return duration, memUsed
}
