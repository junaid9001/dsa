package main

import "fmt"

type Node struct {
	data int
	prev *Node
	next *Node
}

type linkedlist struct {
	header *Node
	tail   *Node
}

func (l *linkedlist) add(n int) {
	val := &Node{data: n}
	if l.header == nil {
		l.header = val
		l.tail = val
		return
	}
	l.tail.next = val
	val.prev = l.tail
	l.tail = val

}

func main() {
	list := linkedlist{}
	list.add(10)
	list.add(10)
	list.add(10)
	list.add(10)

	current := list.header

	for current != nil {
		fmt.Println(current.data)
		current = current.next
	}

	var p interface{}
	p = 1
	p = "hello"
	fmt.Println(p)

}
