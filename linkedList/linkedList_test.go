package linkedList

import (
	"fmt"
	"testing"
)

/* 单链表测试 */
type ListNode struct {
	data any
	next *ListNode
}

func TestSinglyLinkedList(t *testing.T) {
	node1 := &ListNode{data: 1}
	node2 := &ListNode{data: 2}
	node3 := &ListNode{data: 3}

	node1.next = node2
	node2.next = node3

	node := node1
	for node.next != nil {
		fmt.Println("当前node：", node.data, "下一个node：", node.next.data)
		node = node.next
	}
}

/* 双向链表测试 */
type DoublyLinkedList struct {
	data any
	next *DoublyLinkedList
	prev *DoublyLinkedList
}

func TestDoublyLinkedList(t *testing.T) {
	node1 := &DoublyLinkedList{data: 1}
	node2 := &DoublyLinkedList{data: 2}
	node3 := &DoublyLinkedList{data: 3}

	node1.next = node2
	node2.next = node3
	node2.prev = node1
	node3.prev = node2
}

/* 环形链表 */
type CircularLinkedList struct {
	data any
	next *CircularLinkedList
}

func hasCycle(head *CircularLinkedList) bool {
	if head == nil || head.next == nil {
		return false
	}
	slow, fast := head, head
	for fast != nil && fast.next != nil {
		slow = slow.next
		fast = fast.next.next

		if slow == fast {
			return true
		}
	}
	return false
}
func TestCircularLinkedList(t *testing.T) {
	node1 := &CircularLinkedList{data: 1}
	node2 := &CircularLinkedList{data: 2}
	node3 := &CircularLinkedList{data: 3}
	node1.next = node2
	node2.next = node3
	node3.next = node1

	fmt.Println(hasCycle(node1))
}
