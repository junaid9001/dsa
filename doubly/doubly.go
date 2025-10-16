package main

import "fmt"

type Node2 struct {
	data string
	prev *Node2
	next *Node2
}

type linkedlist2 struct {
	header *Node2
}

func (l *linkedlist2) Add(s string) {
	val := &Node2{data: s}

	current := l.header
	if l.header == nil {
		l.header = val
		return
	}

	for current.next != nil {
		current = current.next
	}
	current.next = val
	val.prev = current
}

func (l *linkedlist2) Addfrst(s string) {
	val := &Node2{data: s}
	val.next = l.header
	l.header = val
	neww := l.header.next
	neww.prev = val

}

func main() {
	list2 := linkedlist2{}

	list2.Add("junaid")
	list2.Add("joe")
	list2.Addfrst("frts")
	list2.Add("j")
	current := list2.header

	for current != nil {
		fmt.Println(current.data)
		fmt.Println(current)
		current = current.next
	}
}
