// go does not have the concept of classes thus go does not support class based inheritence as well, unlike c++, java and python which have the concept of classes and inheritance, go dose not hae something like that, it rather uses struct, methods, instances and composition to implement class like properties

// this does not mean that go doe not support oop concepts, it does, but not in the traditionla way like how it does to the other programming languages

package main

import "fmt"

// node represents one node in the linked list and type is a custome type which we are creating, it's like int and string, which is also a type right
type Node struct {
	data int
	next *Node
}

func arraytolinkedlist(arr[]int) *Node {
	if len(arr) == 0 {
		return nil
	}
	head := &Node{data: arr[0]} // node creates the first element in the node while & gives the memory address of that node and stores
	current := head
	for i := 1; i < len(arr); i++ {
		current.next = &Node{data: arr[i]}
		current = current.next
	}
	return head
}

// here head is a ppinter to the first node in the linked list while *node is it's data type, we have it give it's data type in function
func traverse(head *Node) {
	current := head
	for current != nil {
		fmt.Print(current.data, " -> ")
		current = current.next
	}
	fmt.Println("nil") // this adds nil at the end when the traversal is complete
}

func length(head *Node) int {
	count := 0
	current := head
	for current != nil {
		count++
		current = current.next
	}
	return count
}

func searching(head *Node, target int) bool {
	current := head 
	for current != nil {
		if current.data == target {
			return true
		}
		current = current.next
	}
	return false
}

func main() {
	arr := []int{10, 20, 30, 40, 50}
	head := arraytolinkedlist(arr)
	fmt.Print("Original Linked list: ")
	traverse(head)
	fmt.Println("Lenght:", length(head))
	target:= 30
	if searching(head, target) {
		fmt.Println(target, "found in the linked list")
	} else {
		fmt.Println(target, "not found in the linked list")
	}

	// delete the first node
	head = removeHead(head)
	fmt.Print("After deleting first node: ")
	traverse(head)
	// delete the last node
	head = removeTail(head)
	fmt.Print("After deleting last node: ")
	traverse(head)
	// delete node containing target value
	head = removenthposition(head, 2)
	fmt.Print("After deleting 2nd position: ")
	traverse(head)
	// delete node containing target value
	head = removetarget(head, 50)
	fmt.Print("After deleting target 50: ")
	traverse(head)
}