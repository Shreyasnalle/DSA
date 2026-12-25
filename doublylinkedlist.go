package main

import "fmt"

type Nodeee struct {
	data int
	next *Nodeee
	prev *Nodeee
}

func arraytodoublylinkedlist(arr[]int) *Nodeee {
	if len(arr) == 0 {
		return nil
	}
	head := &Nodeee{data: arr[0]}
	current := head
	for i := 1; i < len(arr); i ++ {
		newnode := &Nodeee{data: arr[i]}
		current.next = newnode
		newnode.prev = current
		current = newnode
	}
	return head
}

func traverseforward(head *Nodeee) {
	current := head
	for current != nil {
		fmt.Println(current.data, " -> ")
		current = current.next
	}
	fmt.Println("nil")
}

func traversebackward(head *Nodeee) {
	current := head
	for current.next != nil {
		current = current.next
	}
	for current != nil {
		fmt.Println(current.data, " <-> ")
		current = current.prev
	}
	fmt.Println("nil")
}