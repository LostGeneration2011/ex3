// package main

// import "fmt"

// type Node struct {
// 	data int
// 	next *Node
// }

// type LinkedList struct {
// 	head *Node
// }

// func (ll *LinkedList) Prepend(value int) {
// 	newNode := &Node{data: value, next: ll.head}
// 	ll.head = newNode
// }

// func (ll *LinkedList) Append(value int) {
// 	newNode := &Node{data: value}
// 	if ll.head == nil {
// 		ll.head = newNode
// 		return
// 	}
// 	current := ll.head
// 	for current.next != nil {
// 		current = current.next
// 	}
// 	current.next = newNode
// }

// func (ll *LinkedList) PrintList() {
// 	current := ll.head
// 	for current != nil {
// 		fmt.Printf("%d -> ", current.data)
// 		current = current.next
// 	}
// 	fmt.Println("nil")
// }

// func (ll *LinkedList) Search(value int) bool {
// 	current := ll.head
// 	for current != nil {
// 		if current.data == value {
// 			return true
// 		}
// 		current = current.next
// 	}
// 	return false
// }

// func (ll *LinkedList) Delete(value int) {
// 	if ll.head == nil {
// 		return
// 	}
// 	if ll.head.data == value {
// 		ll.head = ll.head.next
// 		return
// 	}
// 	current := ll.head
// 	for current.next != nil && current.next.data != value {
// 		current = current.next
// 	}
// 	if current.next != nil {
// 		current.next = current.next.next
// 	}
// }

// // 🧠 EXERCISE 1: InsertAt(position, value)
// func (ll *LinkedList) InsertAt(position int, value int) {
// 	if position <= 0 {
// 		fmt.Println("⚠️ Vị trí không hợp lệ")
// 		return
// 	}

// 	newNode := &Node{data: value}

// 	if position == 1 {
// 		newNode.next = ll.head
// 		ll.head = newNode
// 		return
// 	}

// 	current := ll.head
// 	currentPos := 1

// 	for current != nil && currentPos < position-1 {
// 		current = current.next
// 		currentPos++
// 	}

// 	if current == nil {
// 		fmt.Println("⚠️ Vị trí vượt quá chiều dài danh sách")
// 		return
// 	}

// 	newNode.next = current.next
// 	current.next = newNode
// }

// func main() {
// 	ll := LinkedList{}
// 	ll.Append(10)
// 	ll.Append(20)
// 	ll.Append(30)
// 	ll.Append(40)
// 	ll.Append(50)

// 	fmt.Print("Ban đầu:       ")
// 	ll.PrintList()

// 	ll.InsertAt(3, 9999)
// 	fmt.Print("Sau InsertAt:  ")
// 	ll.PrintList()

// 	ll.Delete(20)
// 	fmt.Print("Sau Delete(20): ")
// 	ll.PrintList()

// 	ll.Prepend(5)
// 	fmt.Print("Sau Prepend(5): ")
// 	ll.PrintList()

// 	fmt.Println("Search(10):", ll.Search(10))
// 	fmt.Println("Search(123):", ll.Search(123))
// }
