package main

import "fmt"

type Node struct {
	data string
	next *Node
}

type LinkedList struct {
	head *Node
}

func (l *LinkedList) push(data string) bool {
	node := &Node{
		data: data,
	}
	if l.head == nil {
		l.head = node
		return true
	}
	currentNode := l.head
	for currentNode.next != nil {
		currentNode = currentNode.next
	}
	currentNode.next = node
	return true
}

func (l *LinkedList) pop() bool {
	if l.head == nil {
		return false
	}
	currentNode := l.head
	for currentNode.next.next != nil {
		currentNode = currentNode.next
	}
	currentNode.next = nil
	return true
}

func (l *LinkedList) peek() {
	if l.head == nil {
		fmt.Println("Empty")
	}
	currentNode := l.head
	for currentNode.next != nil {
		currentNode = currentNode.next
	}
	fmt.Println(currentNode.data)
}

func main() {
	newLinkList := LinkedList{}

	newLinkList.push("first")
	newLinkList.peek()
	newLinkList.push("second")
	newLinkList.peek()
	newLinkList.push("third")
	newLinkList.peek()
	
	newLinkList.pop()
	newLinkList.peek()
	newLinkList.pop()
	newLinkList.peek()
}