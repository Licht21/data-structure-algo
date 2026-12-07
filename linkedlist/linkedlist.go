package main

import "fmt"

type Node struct {
	data any
	next *Node
}

type LinkedList struct {
	head *Node
}

func (linkedlist *LinkedList) add(node *Node) {
	if linkedlist.head == nil {
		linkedlist.head = node
	} else {
		currentNode := linkedlist.head
		for currentNode.next != nil {
				currentNode = currentNode.next
			}
		currentNode.next = node
	}
}

func (linkedlist LinkedList) print() {
	if linkedlist.head == nil {
		fmt.Println("None")
		return
	}

	currentNode := linkedlist.head
	for currentNode.next != nil {
		fmt.Println(currentNode.data)
		currentNode = currentNode.next
	}

	fmt.Println(currentNode.data)
}

func main() {
	newLink := LinkedList{}

	newLink.add(&Node{data: "Joko"})
	newLink.add(&Node{data: "Aulia"})
	newLink.add(&Node{data: "Muhammad"})
	newLink.add(&Node{data: "Yusuf"})
	newLink.add(&Node{data: "Eko"})

	newLink.print()
}