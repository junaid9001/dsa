package main

import "fmt"

type Node struct {
	data int
	next *Node
}

type linkedlist struct {
	head *Node
}

func (l *linkedlist) Push(v int) {
	val := &Node{data: v}
	nextt := l.head
	l.head = val
	val.next = nextt
}

func (l *linkedlist) Pop() {
	if l.head == nil {
		fmt.Println("stack is empty")
		return
	}

	l.head = l.head.next
}

func main() {
	list := linkedlist{}
	list.Push(1)
	list.Push(2)
	list.Push(3)
	list.Pop()
	current := list.head

	for current != nil {
		fmt.Println(current.data)
		current = current.next
	}
}
