package main

type HashTableFree struct {
	table []struct {
		first  string
		second string
	}
	size int
}

func NewHashTableFree(sz int) *HashTableFree {
	table := make([]struct {
		first  string
		second string
	}, sz)

	for i := 0; i < sz; i++ {
		table[i].first = "_empty_"
	}

	return &HashTableFree{
		table: table,
		size:  sz,
	}
}

func (h *HashTableFree) Copy() *HashTableFree {
	newTable := NewHashTableFree(h.size)
	copy(newTable.table, h.table)
	return newTable
}

func (h *HashTableFree) GetSize() int {
	return h.size
}

func (h *HashTableFree) GetTable() []struct {
	first  string
	second string
} {
	return h.table
}

func (h *HashTableFree) genHash(key string) int {
	result := 1245
	for i := 0; i < len(key); i++ {
		result += i * int(key[i]) % h.size
	}
	return result % h.size
}

func (h *HashTableFree) Insert(key, value string) bool {
	hash := h.genHash(key)

	if h.table[hash].first == key {
		h.table[hash] = struct {
			first  string
			second string
		}{key, value}
		return true
	}

	if h.table[hash].first == "_empty_" {
		h.table[hash] = struct {
			first  string
			second string
		}{key, value}
		return true
	} else {
		i := 1
		for {
			index := (hash + i) % h.size

			if h.table[index].first == key {
				h.table[index] = struct {
					first  string
					second string
				}{key, value}
				return true
			}

			if h.table[index].first == "_empty_" {
				h.table[index] = struct {
					first  string
					second string
				}{key, value}
				return true
			}

			i++
			if i > h.size*2 {
				return false
			}
		}
	}
}

func (h *HashTableFree) Remove(key string) bool {
	hash := h.genHash(key)

	if h.table[hash].first == key {
		h.table[hash].first = "_empty_"
		return true
	} else {
		i := 1
		for {
			index := (hash + i) % h.size

			if h.table[index].first == key {
				h.table[index].first = "_empty_"
				return true
			}

			i++
			if i > h.size*2 {
				return false
			}
		}
	}
}

func (h *HashTableFree) Find(key string) (string, bool) {
	hash := h.genHash(key)

	if h.table[hash].first == key {
		return h.table[hash].second, true
	} else {
		i := 1
		for {
			index := (hash + i) % h.size

			if h.table[index].first == key {
				return h.table[index].second, true
			}

			i++
			if i > h.size*2 {
				return "", false
			}
		}
	}
}

func (h *HashTableFree) GetStats() (int, int) {
	occupied := 0
	for i := 0; i < h.size; i++ {
		if h.table[i].first != "_empty_" {
			occupied++
		}
	}
	return h.size, occupied
}
