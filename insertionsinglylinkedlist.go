package main

type node struct {
	data int
	next *node
}

func inserthead(head *node, value int) *node {
	newnode := &node{data: value}
	newnode.next = head
	return newnode
}

func inserttail(head *node, value int) *node {
	newnode := &node{data: value}
	if head == nil {
		return newnode
	}
	current := head
	for current.next != nil {
		current = current.next
	}
	current.next = newnode
	return head
}

func insertnth(head *node, value int, n int) *node {
	if n <1 {
		return head
	}
	if n == 1 {
		return inserthead(head, value)
	}
	current := head
	count := 1
	for current != nil && count < n - 1 {
		current = current.next
		count++
	}
	if current == nil {
		return head
	}
	// creating a new node
	newnode := &node{data: value}
	// memory address of the original next is linked to the newnode's next
	newnode.next = current.next
	// memory address of the current node is linked with the newnode
	current.next = newnode
	return head
}

func insertaftertarget(head *node, target int, value int) *node {
	current := head
	for current != nil {
		if current.data == target {
			newnode := &node{data: value}
			newnode.next = current.next
			current.next = newnode
			return head
		}
		current = current.next
	}
	return head
}