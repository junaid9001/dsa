package main

import (
	"fmt"
)

type Node struct {
	data int
	next *Node
}

type linkedlist struct {
	head *Node
}

func (l *linkedlist) Enque(n int) {
	val := &Node{data: n}
	if l.head == nil {
		l.head = val
		return
	}
	current := l.head

	for current.next != nil {
		current = current.next
	}

	current.next = val
}

func (l *linkedlist) Deque() {
	if l.head.next == nil {
		l.head = nil
		return
	}

	l.head = l.head.next
}

var slice []int

func sliceen(n int) {
	slice = append(slice, n)
}

func slicedeque() {
	slice = slice[1:]
}

func main() {
	list := linkedlist{}

	list.Enque(1)
	list.Enque(2)
	list.Enque(3)
	list.Enque(4)
	list.Enque(5)
	list.Deque()

	current := list.head

	for current != nil {
		fmt.Println(current.data)
		current = current.next
	}

	sliceen(10)
	sliceen(20)
	sliceen(30)
	sliceen(40)
	sliceen(50)
	slicedeque()

	slice = append(slice[:1], append([]int{10}, slice[1:]...)...)

	fmt.Println(slice)
}
