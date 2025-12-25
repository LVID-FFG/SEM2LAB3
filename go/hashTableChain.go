package main

type Chain struct {
	key  string
	data string
	next *Chain
}

func NewChain(k, d string) *Chain {
	return &Chain{
		key:  k,
		data: d,
		next: nil,
	}
}

func (c *Chain) GetKey() string {
	return c.key
}

func (c *Chain) GetData() string {
	return c.data
}

func (c *Chain) GetNext() *Chain {
	return c.next
}

func (c *Chain) SetKey(k string) {
	c.key = k
}

func (c *Chain) SetData(d string) {
	c.data = d
}

func (c *Chain) SetNext(n *Chain) {
	c.next = n
}

type HashTableChain struct {
	table []*Chain
	size  int
}

func NewHashTableChain(sz int) *HashTableChain {
	table := make([]*Chain, sz)
	return &HashTableChain{
		table: table,
		size:  sz,
	}
}

func (h *HashTableChain) Copy() *HashTableChain {
	newTable := NewHashTableChain(h.size)

	for i := 0; i < h.size; i++ {
		current := h.table[i]
		if current != nil {
			newTable.table[i] = NewChain(current.key, current.data)
			currentDest := newTable.table[i]
			current = current.next

			for current != nil {
				currentDest.next = NewChain(current.key, current.data)
				currentDest = currentDest.next
				current = current.next
			}
		}
	}

	return newTable
}

func (h *HashTableChain) GetSize() int {
	return h.size
}

func (h *HashTableChain) GetTable() []*Chain {
	return h.table
}

func (h *HashTableChain) genHash(key string) int {
	result := 1245
	for i := 0; i < len(key); i++ {
		result += i * int(key[i]) % h.size
	}
	return result % h.size
}

func (h *HashTableChain) Insert(key, value string) bool {
	hash := h.genHash(key)

	if h.table[hash] == nil {
		h.table[hash] = NewChain(key, value)
		return true
	} else {
		address := h.table[hash]
		for address.next != nil && address.key != key {
			address = address.next
		}
		if address.key == key {
			address.data = value
			return true
		} else {
			address.next = NewChain(key, value)
			return true
		}
	}
}

func (h *HashTableChain) Remove(key string) bool {
	hash := h.genHash(key)
	address := h.table[hash]

	if address == nil {
		return false
	}

	if address.key == key {
		h.table[hash] = address.next
		return true
	}

	for address.next != nil && address.next.key != key {
		address = address.next
	}

	if address.next == nil {
		return false
	}

	address.next = address.next.next
	return true
}

func (h *HashTableChain) Find(key string) (string, bool) {
	hash := h.genHash(key)
	address := h.table[hash]

	if address == nil {
		return "", false
	}

	for address != nil {
		if address.key == key {
			return address.data, true
		}
		address = address.next
	}

	return "", false
}

func (h *HashTableChain) GetStats() (int, int, []int) {
	chainLengths := make([]int, h.size)
	totalElements := 0
	maxChainLength := 0

	for i := 0; i < h.size; i++ {
		length := 0
		current := h.table[i]
		for current != nil {
			length++
			current = current.next
		}
		chainLengths[i] = length
		totalElements += length
		if length > maxChainLength {
			maxChainLength = length
		}
	}

	return h.size, totalElements, chainLengths
}
