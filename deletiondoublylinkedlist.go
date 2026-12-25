package main

type Nodz struct {
	data int
	next *Nodz
	prev *Nodz
}

func removehead(head *Nodz) *Nodz {
	if head == nil {
		return nil
	}
	head = head.next
	if head != nil {
		head.prev = nil
	}
	return head
}

func removetail(head *Nodz) *Nodz {
	if head == nil || head.next == nil {
		return nil
	}
	current := head
	for current.next != nil {
		current = current.next
	}
	current.prev.next = nil // second last elements next is nil, thus we removed the next element
	return head
}

func removenth(head *Nodz, n int) *Nodz {
	if head == nil || n < 1 {
		return head
	}
	if n == 1 {
		return removehead(head)
	}
	current := head
	count := 1
	for current != nil && count < n {
		current = current.next
		count ++
	}
	if current == nil {
		return head
	}
	current.prev.next = current.next
	// connecting the next node to the previous node, and deleting the mid element
	if current.next != nil {
		current.next.prev = current.prev
	}
	return head
}

func removingtarget(head *Nodz, target int) *Nodz {
	current := head 
	for current != nil {
		if current.data == target {
			if current.prev == nil {
				return removehead(head)
			}
			current.prev.next = current.next
			if current.next != nil {
				current.next.prev = current.prev
			}
			return head
		}
		current = current.next
	}
	return head
}

