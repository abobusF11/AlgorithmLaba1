package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	sizes := []int{100, 1000, 5000, 10000, 100000}
	target := -1

	fmt.Println("| Размер массива | Время выполнения | Найден |")
	fmt.Println("|----------------|------------------|--------|")

	for _, n := range sizes {
		arr := GenerateArray(n)
		duration, found := MeasureTime(IsInArray, target, arr)

		fmt.Printf("| %d | %v | %t |\n", n, duration, found)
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

func GenerateArray(n int) []int {
	r := rand.New(rand.NewSource(42))
	arr := make([]int, n)

	for i := 0; i < n; i++ {
		arr[i] = r.Intn(10000)
	}

	return arr
}

func MeasureTime(fn func(int, []int) bool, target int, arr []int) (time.Duration, bool) {
	start := time.Now()
	res := fn(target, arr)
	duration := time.Since(start)
	return duration, res
}
