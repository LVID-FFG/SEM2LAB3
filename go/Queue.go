package main

type QNode struct {
	data     string
	previous *QNode
	next     *QNode
}

func NewQNode(val string, prev, nxt *QNode) *QNode {
	return &QNode{
		data:     val,
		previous: prev,
		next:     nxt,
	}
}

func (n *QNode) GetData() string {
	return n.data
}

func (n *QNode) GetPrevious() *QNode {
	return n.previous
}

func (n *QNode) GetNext() *QNode {
	return n.next
}

func (n *QNode) SetData(newData string) {
	n.data = newData
}

func (n *QNode) SetPrevious(newPrevious *QNode) {
	n.previous = newPrevious
}

func (n *QNode) SetNext(newNext *QNode) {
	n.next = newNext
}

type Queue struct {
	tail *QNode
	head *QNode
}

func NewQueue() *Queue {
	return &Queue{
		tail: nil,
		head: nil,
	}
}

func (q *Queue) Copy() *Queue {
	if q.head == nil {
		return NewQueue()
	}

	newQueue := NewQueue()

	current := q.head
	for current != nil {
		newQueue.Push(current.data)
		current = current.next
	}

	return newQueue
}

func (q *Queue) GetTail() *QNode {
	return q.tail
}

func (q *Queue) GetHead() *QNode {
	return q.head
}

func (q *Queue) SetTail(newTail *QNode) {
	q.tail = newTail
}

func (q *Queue) SetHead(newHead *QNode) {
	q.head = newHead
}

func (q *Queue) Create(data string) bool {
	node := NewQNode(data, nil, nil)
	q.head = node
	q.tail = node
	return true
}

func (q *Queue) Push(data string) bool {
	newNode := NewQNode(data, q.tail, nil)
	if q.tail != nil {
		q.tail.next = newNode
	}
	q.tail = newNode

	if q.head == nil {
		q.head = newNode
	}
	return true
}

func (q *Queue) Pop() (string, bool) {
	if q.head == nil {
		return "", false
	}

	data := q.head.data
	newHead := q.head.next
	if newHead != nil {
		newHead.previous = nil
	}
	q.head = newHead

	if q.head == nil {
		q.tail = nil
	}

	return data, true
}

func (q *Queue) IsEmpty() bool {
	return q.head == nil
}

func (q *Queue) Size() int {
	count := 0
	current := q.head
	for current != nil {
		count++
		current = current.next
	}
	return count
}

func (q *Queue) Peek() (string, bool) {
	if q.head == nil {
		return "", false
	}
	return q.head.data, true
}
