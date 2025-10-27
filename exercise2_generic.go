package main

import "fmt"

// 🧠 EXERCISE 2: Generic LinkedList

type element[T comparable] struct {
	val  T
	next *element[T]
}

type List[T comparable] struct {
	head *element[T]
}

func (l *List[T]) Prepend(value T) {
	newNode := &element[T]{val: value, next: l.head}
	l.head = newNode
}

func (l *List[T]) Append(value T) {
	newNode := &element[T]{val: value}
	if l.head == nil {
		l.head = newNode
		return
	}
	current := l.head
	for current.next != nil {
		current = current.next
	}
	current.next = newNode
}

func (l *List[T]) PrintList() {
	current := l.head
	for current != nil {
		fmt.Printf("%v -> ", current.val)
		current = current.next
	}
	fmt.Println("nil")
}

func (l *List[T]) Search(value T) bool {
	current := l.head
	for current != nil {
		if current.val == value {
			return true
		}
		current = current.next
	}
	return false
}

func (l *List[T]) Delete(value T) {
	if l.head == nil {
		return
	}
	if l.head.val == value {
		l.head = l.head.next
		return
	}
	current := l.head
	for current.next != nil && current.next.val != value {
		current = current.next
	}
	if current.next != nil {
		current.next = current.next.next
	}
}

func (l *List[T]) InsertAt(position int, value T) {
	if position <= 0 {
		fmt.Println("⚠️ Vị trí không hợp lệ")
		return
	}

	newNode := &element[T]{val: value}

	if position == 1 {
		newNode.next = l.head
		l.head = newNode
		return
	}

	current := l.head
	currentPos := 1
	for current != nil && currentPos < position-1 {
		current = current.next
		currentPos++
	}

	if current == nil {
		fmt.Println("⚠️ Vị trí vượt quá chiều dài danh sách")
		return
	}

	newNode.next = current.next
	current.next = newNode
}

// ------------------ DEMO ------------------

func main() {
	// LinkedList kiểu int
	intList := List[int]{}
	intList.Append(10)
	intList.Append(20)
	intList.Append(30)
	intList.Append(40)
	intList.Append(50)

	fmt.Println("Danh sách int:")
	intList.PrintList()

	intList.InsertAt(3, 9999)
	fmt.Println("Sau InsertAt(3,9999):")
	intList.PrintList()

	// LinkedList kiểu string
	strList := List[string]{}
	strList.Append("coffee")
	strList.Append("milk")
	strList.Append("sugar")

	fmt.Println("\nDanh sách string:")
	strList.PrintList()

	strList.InsertAt(2, "ESPRESSO")
	fmt.Println("Sau InsertAt(2,ESPRESSO):")
	strList.PrintList()
}
