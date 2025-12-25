package main

type FLNode struct {
	data string
	next *FLNode
}

func NewFLNode(val string, next *FLNode) *FLNode {
	return &FLNode{
		data: val,
		next: next,
	}
}

func (n *FLNode) GetData() string {
	return n.data
}

func (n *FLNode) GetNext() *FLNode {
	return n.next
}

func (n *FLNode) SetData(newData string) {
	n.data = newData
}

func (n *FLNode) SetNext(newNext *FLNode) {
	n.next = newNext
}

type FList struct {
	head *FLNode
}

func NewFList() *FList {
	return &FList{
		head: nil,
	}
}

func (f *FList) Copy() *FList {
	if f.head == nil {
		return NewFList()
	}

	newList := NewFList()

	current := f.head
	for current != nil {
		newList.AddTail(current.data)
		current = current.next
	}

	return newList
}

func (f *FList) GetHead() *FLNode {
	return f.head
}

func (f *FList) SetHead(newHead *FLNode) {
	f.head = newHead
}

func (f *FList) Create(data string) bool {
	f.head = NewFLNode(data, nil)
	return true
}

func (f *FList) GetByIndex(index int) (*FLNode, bool) {
	current := f.head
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

func (f *FList) GetByData(data string) (*FLNode, bool) {
	current := f.head
	for current != nil {
		if current.data == data {
			return current, true
		}
		current = current.next
	}

	return nil, false
}

func (f *FList) GetParent(targetNode *FLNode) *FLNode {
	if f.head == nil || f.head == targetNode {
		return nil
	}

	current := f.head
	for current.next != nil {
		if current.next == targetNode {
			return current
		}
		current = current.next
	}

	return nil
}

func (f *FList) AddTail(data string) bool {
	newNode := NewFLNode(data, nil)

	if f.head == nil {
		f.head = newNode
		return true
	}

	current := f.head
	for current.next != nil {
		current = current.next
	}
	current.next = newNode
	return true
}

func (f *FList) AddHead(data string) bool {
	newNode := NewFLNode(data, f.head)
	f.head = newNode
	return true
}

func (f *FList) AddAfter(ptr *FLNode, data string) bool {
	if ptr == nil {
		return false
	}
	newNode := NewFLNode(data, ptr.next)
	ptr.next = newNode
	return true
}

func (f *FList) AddBefore(ptr *FLNode, data string) bool {
	if ptr == nil {
		return false
	}

	if f.head == ptr {
		return f.AddHead(data)
	}

	parent := f.GetParent(ptr)
	if parent != nil {
		newNode := NewFLNode(data, ptr)
		parent.next = newNode
		return true
	}
	return false
}

func (f *FList) DeleteTail() bool {
	if f.head == nil {
		return false
	}

	if f.head.next == nil {
		f.head = nil
		return true
	}

	current := f.head
	for current.next.next != nil {
		current = current.next
	}

	current.next = nil
	return true
}

func (f *FList) DeleteHead() bool {
	if f.head == nil {
		return false
	}

	f.head = f.head.next
	return true
}

func (fl *FList) DeleteAfter(ptr *FLNode) bool {
	if fl.head == nil {
		return false
	}

	if ptr == nil {
		return false
	}

	if ptr.GetNext() == nil {
		return false
	}

	ptr.SetNext(ptr.GetNext().GetNext())
	return true
}

func (f *FList) DeleteBefore(ptr *FLNode) bool {
	if f.head == ptr {
		return false
	}

	if f.head.next == ptr {
		return f.DeleteHead()
	}

	grandParent := f.GetParent(f.GetParent(ptr))
	if grandParent != nil && grandParent.next != nil {
		grandParent.next = ptr
		return true
	}
	return false
}

func (f *FList) DeleteData(data string) bool {
	if f.head == nil {
		return false
	}

	if f.head.data == data {
		return f.DeleteHead()
	}

	current := f.head
	for current.next != nil {
		if current.next.data == data {
			return f.DeleteAfter(current)
		}
		current = current.next
	}

	return false
}

func (f *FList) Size() int {
	count := 0
	current := f.head
	for current != nil {
		count++
		current = current.next
	}
	return count
}
