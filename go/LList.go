package main

type LLNode struct {
	data     string
	previous *LLNode
	next     *LLNode
}

func NewLLNode(val string, prev, nxt *LLNode) *LLNode {
	return &LLNode{
		data:     val,
		previous: prev,
		next:     nxt,
	}
}

func (n *LLNode) GetData() string {
	return n.data
}

func (n *LLNode) GetPrevious() *LLNode {
	return n.previous
}

func (n *LLNode) GetNext() *LLNode {
	return n.next
}

func (n *LLNode) SetData(newData string) {
	n.data = newData
}

func (n *LLNode) SetPrevious(newPrevious *LLNode) {
	n.previous = newPrevious
}

func (n *LLNode) SetNext(newNext *LLNode) {
	n.next = newNext
}

type LList struct {
	tail *LLNode
	head *LLNode
}

func NewLList() *LList {
	return &LList{
		tail: nil,
		head: nil,
	}
}

func (l *LList) Copy() *LList {
	if l.head == nil {
		return NewLList()
	}

	newList := NewLList()

	current := l.head
	for current != nil {
		newList.AddTail(current.data)
		current = current.next
	}

	return newList
}

func (l *LList) GetTail() *LLNode {
	return l.tail
}

func (l *LList) GetHead() *LLNode {
	return l.head
}

func (l *LList) SetTail(newTail *LLNode) {
	l.tail = newTail
}

func (l *LList) SetHead(newHead *LLNode) {
	l.head = newHead
}

func (l *LList) Create(data string) bool {
	node := NewLLNode(data, nil, nil)
	l.head = node
	l.tail = node
	return true
}

func (l *LList) GetByIndex(index int) (*LLNode, bool) {
	current := l.head
	currentIndex := 0

	for current != nil {
		if currentIndex == index {
			return current, true
		}
		current = current.next
		currentIndex++
	}

	return nil, false
}

func (l *LList) GetByData(data string) (*LLNode, bool) {
	current := l.head
	for current != nil {
		if current.data == data {
			return current, true
		}
		current = current.next
	}

	return nil, false
}

func (l *LList) AddTail(data string) bool {
	newNode := NewLLNode(data, l.tail, nil)
	if l.tail != nil {
		l.tail.next = newNode
	}
	l.tail = newNode

	if l.head == nil {
		l.head = newNode
	}
	return true
}

func (l *LList) AddHead(data string) bool {
	newNode := NewLLNode(data, nil, l.head)

	if l.head != nil {
		l.head.previous = newNode
	}

	l.head = newNode

	if l.tail == nil {
		l.tail = newNode
	}
	return true
}

func (l *LList) AddAfter(ptr *LLNode, data string) bool {
	if ptr == nil {
		return false
	}

	if ptr.next == nil {
		return l.AddTail(data)
	}

	newNode := NewLLNode(data, ptr, ptr.next)
	ptr.next = newNode
	if newNode.next != nil {
		newNode.next.previous = newNode
	}
	return true
}

func (l *LList) AddBefore(ptr *LLNode, data string) bool {
	if ptr == nil {
		return false
	}

	if l.head == ptr {
		return l.AddHead(data)
	}

	newNode := NewLLNode(data, ptr.previous, ptr)
	if ptr.previous != nil {
		ptr.previous.next = newNode
	}
	ptr.previous = newNode
	return true
}

func (l *LList) DeleteTail() bool {
	if l.tail == nil {
		return false
	}

	if l.tail.previous == nil {
		l.head = nil
		l.tail = nil
		return true
	}

	newTail := l.tail.previous
	newTail.next = nil
	l.tail = newTail
	return true
}

func (l *LList) DeleteHead() bool {
	if l.head == nil {
		return false
	}

	newHead := l.head.next
	if newHead != nil {
		newHead.previous = nil
	}
	l.head = newHead

	if l.head == nil {
		l.tail = nil
	}
	return true
}

func (l *LList) DeleteAfter(ptr *LLNode) bool {
	if ptr == nil {
		return false
	}

	if ptr.next == nil {
		return false
	}

	if ptr.next == l.tail {
		return l.DeleteTail()
	}

	toDelete := ptr.next
	newNext := toDelete.next

	ptr.next = newNext
	if newNext != nil {
		newNext.previous = ptr
	}
	return true
}

func (l *LList) DeleteBefore(ptr *LLNode) bool {
	if ptr == nil || ptr.previous == nil {
		return false
	}

	if l.head == ptr {
		return false
	}

	if ptr.previous == l.head {
		return l.DeleteHead()
	}

	toDelete := ptr.previous
	newPrevious := toDelete.previous

	ptr.previous = newPrevious
	if newPrevious != nil {
		newPrevious.next = ptr
	}
	return true
}

func (l *LList) DeleteData(data string) bool {
	current := l.head

	for current != nil {
		if current.data == data {
			switch current {
			case l.head:
				return l.DeleteHead()
			case l.tail:
				return l.DeleteTail()
			default:
				current.previous.next = current.next
				current.next.previous = current.previous
				return true
			}
		}
		current = current.next
	}

	return false
}

func (l *LList) Size() int {
	count := 0
	current := l.head
	for current != nil {
		count++
		current = current.next
	}
	return count
}
