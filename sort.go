package main

import "fmt"

func Swap(arr []int, i int) {
	arr[i], arr[i+1] = arr[i+1], arr[i]
}

func BubbleSort(arr []int) {
	n := len(arr)

	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if arr[j] > arr[j+1] {
				Swap(arr, j)
			}
		}
	}
}

func main() {
	numbers := []int{5, 2, 8, 1, 9, 3}

	fmt.Println("Before sorting:", numbers)

	BubbleSort(numbers)

	fmt.Println("After sorting:", numbers)
}
