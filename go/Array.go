package main

type Array struct {
	data []string
}

func NewArray() *Array {
	return &Array{
		data: make([]string, 0),
	}
}

func (a *Array) Copy() *Array {
	newArray := NewArray()
	newArray.data = make([]string, len(a.data))
	copy(newArray.data, a.data)
	return newArray
}

func (a *Array) GetSize() int {
	return len(a.data)
}

func (a *Array) GetData() []string {
	return a.data
}

func (a *Array) SetData(newData []string) {
	a.data = newData
}

func (a *Array) PushEnd(value string) {
	a.data = append(a.data, value)
}

func (a *Array) Push(value string, index int) bool {
	if index < 0 {
		a.data = append([]string{value}, a.data...)
		return true
	}

	if index >= len(a.data) {
		a.PushEnd(value)
		return true
	}

	a.data = append(a.data[:index+1], a.data[index:]...)
	a.data[index] = value
	return true
}

func (a *Array) Remove(index int) bool {
	if len(a.data) == 0 {
		return false
	}

	if index < 0 || index >= len(a.data) {
		return false
	}

	if len(a.data) == 1 {
		a.data = make([]string, 0)
		return true
	}

	a.data = append(a.data[:index], a.data[index+1:]...)
	return true
}

func (a *Array) Swap(value string, index int) bool {
	if len(a.data) == 0 {
		return false
	}

	if index < 0 || index >= len(a.data) {
		return false
	}

	a.data[index] = value
	return true
}

func (a *Array) Get(index int) (string, bool) {
	if len(a.data) == 0 {
		return "", false
	}

	if index < 0 || index >= len(a.data) {
		return "", false
	}

	return a.data[index], true
}
