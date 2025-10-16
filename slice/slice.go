package main

import "fmt"

func insert(slice []int, index, value int) {
	slice = append(slice[:index], append([]int{value}, slice[index:]...)...)
}

func main() {
	slice := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	insert(slice, 1, 1000)

	fmt.Println(slice)
	s := "1n"
	fmt.Println(int(s[0] - '0'))
	secondlargest()

}

func secondlargest() {
	slice := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	largest := 0
	secondlargest := 0

	for _, val := range slice {
		if val > largest {
			secondlargest = largest
			largest = val
		}
	}

	fmt.Printf("largest %v, second largest %v", largest, secondlargest)
}

func mergesorted() {
	arr1 := []int{1, 3, 5, 7, 9, 11}
	arr2 := []int{2, 4, 6, 8, 10, 12}
	var mod []int
	i, j := 0, 0
	for i < len(arr1) && j < len(arr2) {
		if arr1[i] < arr2[i] {
			mod = append(mod, arr1[i])
		} else {

		}
	}
}
