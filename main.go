package main

import (
	"fmt"
)

type Node struct {
	data int
	next *Node
}

type linkedlist struct {
	header *Node
	size   int
}

func (l *linkedlist) insert(data int) {
	new := &Node{data: data}
	new.next = l.header
	l.header = new
	l.size++
}

func (l *linkedlist) deletefrst() {
	scnd := l.header.next
	l.header = scnd

}

func (l *linkedlist) deletelast() {
	current := l.header

	for current.next.next != nil {
		current = current.next
	}
	current.next = nil

}

func (l *linkedlist) insertend(n int) {
	val := &Node{data: n}

	if l.header == nil {
		l.header = val
	}
	current := l.header

	for current.next != nil {
		current = current.next
	}
	current.next = val
}

func (l *linkedlist) deletebyvalue(n int) {
	current := l.header

	for current.next.data != n {
		current = current.next
	}

	current.next = current.next.next

}

func main() {
	list := linkedlist{}
	frst := &Node{data: 1}
	list.header = frst
	scnd := &Node{data: 2}
	frst.next = scnd
	thrd := &Node{data: 3}
	scnd.next = thrd

	newhead := &Node{data: 0}
	newhead.next = frst
	list.header = newhead

	list.insert(-1)
	list.insert(-2)
	list.insertend(4)
	list.deletefrst()
	list.deletelast()
	list.deletebyvalue(0)

	current := list.header

	for current != nil {
		fmt.Println(current.data)
		current = current.next
	}

}
