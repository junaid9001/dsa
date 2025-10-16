package main

import "fmt"

func enque(m *[]int, val int) {
	*m = append(*m, val)
}

func dequeue(m *[]int) {
	*m = (*m)[1:]
}

func main() {
	slice := []int{1, 2, 3, 4, 5, 6}
	enque(&slice, 100)
	dequeue(&slice)
	fmt.Println(slice)
}
