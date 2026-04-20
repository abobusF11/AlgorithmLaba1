package main

import (
	"fmt"
	"math/rand"
	"sort"
	"time"
)

func main() {
	sizes := []int{100, 1000, 5000, 10000, 100000}
	target := -1 // гарантированно отсутствует

	fmt.Println("| Размер массива | Время выполнения | Результат поиска |")
	fmt.Println("|----------------|------------------|------------------|")

	for _, n := range sizes {
		arr := GenerateSortedArray(n)
		duration, result := MeasureTime(BinarySearch, arr, target)

		fmt.Printf("| %d | %v | %d |\n", n, duration, result)
	}
}

func BinarySearch(arr []int, target int) int {
	left := 0
	right := len(arr) - 1

	for left <= right {
		mid := (left + right) / 2

		if arr[mid] == target {
			return mid
		} else if arr[mid] > target {
			right = mid - 1
		} else {
			left = mid + 1
		}
	}

	return -1
}

func GenerateSortedArray(n int) []int {
	r := rand.New(rand.NewSource(42))
	arr := make([]int, n)

	for i := 0; i < n; i++ {
		arr[i] = r.Intn(10000)
	}

	sort.Ints(arr)
	return arr
}

func MeasureTime(fn func([]int, int) int, arr []int, target int) (time.Duration, int) {
	start := time.Now()
	res := fn(arr, target)
	duration := time.Since(start)
	return duration, res
}
