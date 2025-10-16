package main

import "fmt"

type Node struct {
	data int
	next *Node
}

type linkedlist struct {
	head *Node
}

func (l *linkedlist) transform(n []int) {
	if len(n) <= 0 {
		return
	}
	v := &Node{data: n[0]}
	l.head = v

	current := l.head

	for i := 1; i < len(n); i++ {
		v := &Node{data: n[i]}
		current.next = v
		current = current.next
	}
}

func main() {
	list := linkedlist{}
	arr := []int{1, 2, 3, 4, 5, 100, 200, 300, 400, 500, 600, 700, 800, 900, 1000}
	list.transform(arr)

	current := list.head

	for current != nil {
		fmt.Println(current.data, " ", current.next)
		current = current.next
	}
}
