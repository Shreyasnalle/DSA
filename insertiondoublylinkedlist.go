package main

import "fmt"

type Node struct {
	data int
	next *Node
	prev *Node
}

func insertHead(head *Node, value int) *Node {
	newNode := &Node{data: value}
	newNode.next = head
	if head != nil {
		head.prev = newNode
	}
	return newNode
}

func insertTail(head *Node, value int) *Node {
	newNode := &Node{data: value}
	if head == nil {
		return newNode
	}
	current := head
	for current.next != nil {
		current = current.next
	}
	current.next = newNode
	newNode.prev = current
	return head
}

func insertNth(head *Node, value int, n int) *Node {
	if n < 1 {
		return head
	}
	if n == 1 {
		return insertHead(head, value)
	}
	current := head
	count := 1
	for current != nil && count < n-1 {
		current = current.next
		count++
	}
	if current == nil {
		return head
	}
	newNode := &Node{data: value}
	newNode.next = current.next
	newNode.prev = current
	if current.next != nil {
		current.next.prev = newNode
	}
	current.next = newNode
	return head
}

func insertAfterTarget(head *Node, target int, value int) *Node {
	current := head
	for current != nil {
		if current.data == target {
			newNode := &Node{data: value}
			newNode.next = current.next
			newNode.prev = current
			if current.next != nil {
				current.next.prev = newNode
			}
			current.next = newNode
			return head
		}
		current = current.next
	}
	return head
}

func traverseForward(head *Node) {
	current := head
	for current != nil {
		fmt.Print(current.data, " <-> ")
		current = current.next
	}
	fmt.Println("nil")
}

func arrayToDLL(arr []int) *Node {
	if len(arr) == 0 {
		return nil
	}
	head := &Node{data: arr[0]}
	current := head
	for i := 1; i < len(arr); i++ {
		newNode := &Node{data: arr[i]}
		current.next = newNode
		newNode.prev = current
		current = newNode
	}
	return head
}
