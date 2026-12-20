package main

type Nodee struct {
	data int
	next *Node
}

func removeHead(head *Node) *Node {
	if head == nil {
		return nil
	}
	head = head.next
	return head
}

func removeTail(head *Node) *Node {
	if head == nil || head.next == nil {
		return nil
	}
	current := head
	for current.next.next != nil {
		current = current.next
	} 
	current.next = nil
	return head
}

func removenthposition(head *Node, n int) *Node {
	if head == nil || n < 1 {
		return head
	}
	// if the first node needs to be deleted
	if n == 1 {
		return head.next
	}
	// reach the node just before the nth node
	current := head
	count := 1
	for current != nil && count < n - 1 {
		current = current.next
		count++
	}
	// checking if the position exists or not, becasue it is possible that the position being asked for is not at all present in the linked list
	if current == nil || current.next == nil {
		return head
	}
	// just skip the nth position element
	current.next = current.next.next
	return head
}

func removetarget(head *Node, target int) *Node {
	if head == nil {
		return nil
	}
	if head.data == target {
		return head.next
	}
	current := head
	for current.next != nil {
		if current.next.data == target {
			current.next = current.next.next
			return head
		}
		current = current.next
	}
	return head
}