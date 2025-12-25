package main

type SNode struct {
	data string
	next *SNode
}

func NewSNode(val string, next *SNode) *SNode {
	return &SNode{
		data: val,
		next: next,
	}
}

func (n *SNode) GetData() string {
	return n.data
}

func (n *SNode) GetNext() *SNode {
	return n.next
}

func (n *SNode) SetData(newData string) {
	n.data = newData
}

func (n *SNode) SetNext(newNext *SNode) {
	n.next = newNext
}

type Stack struct {
	head *SNode
}

func NewStack() *Stack {
	return &Stack{
		head: nil,
	}
}

func (s *Stack) Copy() *Stack {
	if s.head == nil {
		return NewStack()
	}

	newStack := NewStack()

	var elements []string
	current := s.head
	for current != nil {
		elements = append(elements, current.data)
		current = current.next
	}

	for i := len(elements) - 1; i >= 0; i-- {
		if i == len(elements)-1 {
			newStack.Create(elements[i])
		} else {
			newStack.Push(elements[i])
		}
	}

	return newStack
}

func (s *Stack) GetHead() *SNode {
	return s.head
}

func (s *Stack) SetHead(newHead *SNode) {
	s.head = newHead
}

func (s *Stack) Create(data string) bool {
	s.head = NewSNode(data, nil)
	return true
}

func (s *Stack) Push(data string) bool {
	newNode := NewSNode(data, s.head)
	s.head = newNode
	return true
}

func (s *Stack) Pop() (string, bool) {
	if s.head == nil {
		return "", false
	}

	data := s.head.data
	s.head = s.head.next
	return data, true
}

func (s *Stack) IsEmpty() bool {
	return s.head == nil
}

func (s *Stack) Size() int {
	count := 0
	current := s.head
	for current != nil {
		count++
		current = current.next
	}
	return count
}

func (s *Stack) Peek() (string, bool) {
	if s.head == nil {
		return "", false
	}
	return s.head.data, true
}
