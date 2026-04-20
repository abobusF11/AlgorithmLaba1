package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	sizes := []int{100, 1000, 5000, 10000, 100000}

	fmt.Println("| Размер массива | Время выполнения | Второй максимум |")
	fmt.Println("|----------------|------------------|------------------|")

	for _, n := range sizes {
		arr := GenerateArray(n)
		duration, result := MeasureTime(SecondMaxInArr, arr)

		fmt.Printf("| %d | %v | %d |\n", n, duration, result)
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

func GenerateArray(n int) []int {
	r := rand.New(rand.NewSource(42))
	arr := make([]int, n)

	for i := 0; i < n; i++ {
		arr[i] = r.Intn(10000)
	}

	return arr
}

func MeasureTime(fn func([]int) int, arr []int) (time.Duration, int) {
	start := time.Now()
	res := fn(arr)
	duration := time.Since(start)
	return duration, res
}
