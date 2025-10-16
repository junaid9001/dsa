package main

import "fmt"

var slice []int

func Push(x int) {
	slice = append(slice, x)
}

func Pop() {
	slice = slice[:len(slice)-1]
}

func Peek() {
	fmt.Println(slice[len(slice)-1])
}

func main() {
	Push(1)
	Push(2)
	Push(3)
	Peek()

	fmt.Println(slice)
}
