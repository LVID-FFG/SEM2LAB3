/*
go test ./... -coverprofile=coverage.out
go test -bench=. -benchtime=100000x ./...
go tool cover -html=coverage.out -o coverage.html
*/
package main

import (
	"fmt"
	"math/rand"
	"strconv"
	"testing"
	"time"
)

func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

func randomKey() string {
	return randomString(10)
}

func randomValue() string {
	return randomString(20)
}

func randomArray(size int) *Array {
	arr := NewArray()
	for i := 0; i < size; i++ {
		arr.PushEnd(randomString(5))
	}
	return arr
}

func randomFList(size int) *FList {
	flist := NewFList()
	if size > 0 {
		flist.Create(randomString(5))
		for i := 1; i < size; i++ {
			flist.AddTail(randomString(5))
		}
	}
	return flist
}

func randomLList(size int) *LList {
	llist := NewLList()
	if size > 0 {
		llist.Create(randomString(5))
		for i := 1; i < size; i++ {
			llist.AddTail(randomString(5))
		}
	}
	return llist
}

func randomStack(size int) *Stack {
	stack := NewStack()
	if size > 0 {
		stack.Create(randomString(5))
		for i := 1; i < size; i++ {
			stack.Push(randomString(5))
		}
	}
	return stack
}

func randomQueue(size int) *Queue {
	queue := NewQueue()
	if size > 0 {
		queue.Create(randomString(5))
		for i := 1; i < size; i++ {
			queue.Push(randomString(5))
		}
	}
	return queue
}

func randomRBTree(size int) *RBTree {
	tree := NewRBTree()
	added := make(map[int]bool)
	for i := 0; i < size; i++ {
		val := rand.Intn(10000)
		for added[val] {
			val = rand.Intn(10000)
		}
		tree.Add(val)
		added[val] = true
	}
	return tree
}

func randomHashTableChain(size int) *HashTableChain {
	hash := NewHashTableChain(50)
	addedKeys := make(map[string]bool)
	for i := 0; i < size; i++ {
		key := randomKey()
		for addedKeys[key] {
			key = randomKey()
		}
		hash.Insert(key, randomValue())
		addedKeys[key] = true
	}
	return hash
}

func randomHashTableFree(size int) *HashTableFree {
	hash := NewHashTableFree(100)
	addedKeys := make(map[string]bool)
	for i := 0; i < size; i++ {
		key := randomKey()
		for addedKeys[key] {
			key = randomKey()
		}
		hash.Insert(key, randomValue())
		addedKeys[key] = true
	}
	return hash
}

func checkBasicRBProperties(t *testing.T, node *RBNode) {
	if node == nil {
		return
	}
	if node.GetColor() == RED {
		if left := node.GetLeft(); left != nil && left.GetColor() == RED {
			t.Errorf("Красный узел %d имеет красного левого потомка %d", node.GetData(), left.GetData())
		}
		if right := node.GetRight(); right != nil && right.GetColor() == RED {
			t.Errorf("Красный узел %d имеет красного правого потомка %d", node.GetData(), right.GetData())
		}
	}
	checkBasicRBProperties(t, node.GetLeft())
	checkBasicRBProperties(t, node.GetRight())
}

func checkRedBlackProperties(t *testing.T, node *RBNode) {
	if node == nil {
		return
	}
	if node.GetColor() == RED {
		if left := node.GetLeft(); left != nil && left.GetColor() == RED {
			t.Error("Красный узел имеет красного левого потомка")
		}
		if right := node.GetRight(); right != nil && right.GetColor() == RED {
			t.Error("Красный узел имеет красного правого потомка")
		}
	}
	checkRedBlackProperties(t, node.GetLeft())
	checkRedBlackProperties(t, node.GetRight())
}

func TestArray_BasicOperations(t *testing.T) {
	arr := NewArray()

	for i := 0; i < 100; i++ {
		val := "item" + strconv.Itoa(i)
		arr.PushEnd(val)
		if arr.GetSize() != i+1 {
			t.Errorf("Ожидаемый размер %d, получен %d", i+1, arr.GetSize())
		}
	}

	for i := 0; i < 100; i++ {
		expected := "item" + strconv.Itoa(i)
		got, ok := arr.Get(i)
		if !ok || got != expected {
			t.Errorf("Get(%d): ожидалось %s, получено %s, ok=%v", i, expected, got, ok)
		}
	}

	success := arr.Swap("newItem0", 0)
	if !success {
		t.Error("Swap должен быть успешным")
	}
	if val, ok := arr.Get(0); !ok || val != "newItem0" {
		t.Errorf("Swap не удался, получено %s", val)
	}

	success = arr.Push("inserted", 5)
	if !success {
		t.Error("Push должен быть успешным")
	}
	if val, ok := arr.Get(5); !ok || val != "inserted" {
		t.Errorf("Push по индексу не удался, получено %s", val)
	}
	if arr.GetSize() != 101 {
		t.Errorf("Ожидаемый размер 101 после вставки, получен %d", arr.GetSize())
	}

	success = arr.Remove(5)
	if !success {
		t.Error("Remove должен быть успешным")
	}
	if val, ok := arr.Get(5); !ok || val == "inserted" {
		t.Errorf("Remove не удался")
	}
	if arr.GetSize() != 100 {
		t.Errorf("Ожидаемый размер 100 после удаления, получен %d", arr.GetSize())
	}
}

func TestArray_EdgeCases(t *testing.T) {
	arr := NewArray()

	if _, ok := arr.Get(0); ok {
		t.Error("Get из пустого массива должен возвращать false")
	}

	if arr.Remove(0) {
		t.Error("Remove из пустого массива должен возвращать false")
	}

	if arr.Swap("value", 0) {
		t.Error("Swap на пустом массиве должен возвращать false")
	}

	arr.PushEnd("item")
	if _, ok := arr.Get(-1); ok {
		t.Error("Get с отрицательным индексом должен возвращать false")
	}
	if _, ok := arr.Get(10); ok {
		t.Error("Get с индексом вне границ должен возвращать false")
	}
	if arr.Remove(-1) {
		t.Error("Remove с отрицательным индексом должен возвращать false")
	}
	if arr.Remove(10) {
		t.Error("Remove с индексом вне границ должен возвращать false")
	}
	if arr.Swap("value", -1) {
		t.Error("Swap с отрицательным индексом должен возвращать false")
	}
	if arr.Swap("value", 10) {
		t.Error("Swap с индексом вне границ должен возвращать false")
	}

	if !arr.Push("value", -1) {
		t.Error("Push с отрицательным индексом должен корректно обрабатываться")
	}
}

func TestArray_Copy(t *testing.T) {
	arr := NewArray()
	for i := 0; i < 10; i++ {
		arr.PushEnd("item" + strconv.Itoa(i))
	}

	copyArr := arr.Copy()
	if copyArr.GetSize() != arr.GetSize() {
		t.Errorf("Несоответствие размера копии: оригинал=%d, копия=%d", arr.GetSize(), copyArr.GetSize())
	}

	arr.Swap("modified", 0)

	if val, ok := copyArr.Get(0); !ok || val == "modified" {
		t.Error("Копия должна быть независимой от оригинала")
	}
}

func TestArray_PushEdgeCases(t *testing.T) {
	arr := NewArray()

	arr.PushEnd("a")
	arr.PushEnd("b")
	arr.PushEnd("c")

	if !arr.Push("start", 0) {
		t.Error("Push в начало должен быть успешным")
	}
	if val, _ := arr.Get(0); val != "start" {
		t.Error("Push в начало не удался")
	}

	if !arr.Push("middle", 2) {
		t.Error("Push в середину должен быть успешным")
	}
	if val, _ := arr.Get(2); val != "middle" {
		t.Error("Push в середину не удался")
	}

	if !arr.Push("end", 100) {
		t.Error("Push с большим индексом должен добавлять в конец")
	}
}

func TestArray_RemoveEdgeCases(t *testing.T) {
	arr := NewArray()
	arr.PushEnd("a")
	arr.PushEnd("b")
	arr.PushEnd("c")

	if !arr.Remove(0) {
		t.Error("Удаление первого элемента должно быть успешным")
	}
	if val, _ := arr.Get(0); val != "b" {
		t.Error("Удаление первого элемента не удалось")
	}

	if !arr.Remove(arr.GetSize() - 1) {
		t.Error("Удаление последнего элемента должно быть успешным")
	}
	if arr.GetSize() != 1 {
		t.Error("Несоответствие размера после удаления последнего элемента")
	}

	if !arr.Remove(0) {
		t.Error("Удаление единственного элемента должно быть успешным")
	}
	if arr.GetSize() != 0 {
		t.Error("Массив должен быть пустым")
	}
	if arr.Remove(0) {
		t.Error("Удаление из пустого массива должно завершиться неудачей")
	}
}

func TestArray_RandomOperations(t *testing.T) {
	rand.Seed(time.Now().UnixNano())
	arr := NewArray()
	operations := 1000

	for i := 0; i < operations; i++ {
		op := rand.Intn(5)
		switch op {
		case 0:
			arr.PushEnd(randomString(5))
		case 1:
			idx := rand.Intn(arr.GetSize() + 1)
			arr.Push(randomString(5), idx)
		case 2:
			if arr.GetSize() > 0 {
				idx := rand.Intn(arr.GetSize())
				arr.Remove(idx)
			}
		case 3:
			if arr.GetSize() > 0 {
				idx := rand.Intn(arr.GetSize())
				arr.Get(idx)
			}
		case 4:
			if arr.GetSize() > 0 {
				idx := rand.Intn(arr.GetSize())
				arr.Swap(randomString(5), idx)
			}
		}

		if arr.GetSize() < 0 {
			t.Errorf("Отрицательный размер после операции %d", i)
		}
	}
}

func TestArray_StressTest(t *testing.T) {
	rand.Seed(time.Now().UnixNano())
	arr := NewArray()
	const operations = 10000

	for i := 0; i < operations; i++ {
		if i%3 == 0 {
			arr.PushEnd(randomString(5))
		} else if i%3 == 1 && arr.GetSize() > 0 {
			idx := rand.Intn(arr.GetSize())
			arr.Get(idx)
		} else if i%3 == 2 && arr.GetSize() > 0 {
			idx := rand.Intn(arr.GetSize())
			arr.Remove(idx)
		}
	}

	if arr.GetSize() < 0 {
		t.Error("Отрицательный размер после стресс-теста")
	}
}

func TestFList_BasicOperations(t *testing.T) {
	flist := NewFList()

	if !flist.Create("first") {
		t.Error("Create не удался")
	}
	if flist.GetHead() == nil || flist.GetHead().GetData() != "first" {
		t.Error("Create некорректно установил голову")
	}

	for i := 1; i < 10; i++ {
		val := "item" + strconv.Itoa(i)
		if !flist.AddTail(val) {
			t.Errorf("AddTail не удался для %s", val)
		}
	}

	if flist.Size() != 10 {
		t.Errorf("Ожидаемый размер 10, получен %d", flist.Size())
	}

	for i := 0; i < 10; i++ {
		node, ok := flist.GetByIndex(i)
		expected := "item" + strconv.Itoa(i)
		if i == 0 {
			expected = "first"
		}
		if !ok || node.GetData() != expected {
			t.Errorf("GetByIndex(%d): ожидалось %s, получено %s", i, expected, node.GetData())
		}
	}

	node, ok := flist.GetByData("item5")
	if !ok || node.GetData() != "item5" {
		t.Error("GetByData не удался для существующего значения")
	}

	_, ok = flist.GetByData("nonexistent")
	if ok {
		t.Error("GetByData должен возвращать false для несуществующего значения")
	}

	if !flist.AddHead("newHead") {
		t.Error("AddHead не удался")
	}
	if flist.GetHead().GetData() != "newHead" {
		t.Error("AddHead некорректно обновил голову")
	}

	targetNode, _ := flist.GetByIndex(5)
	if !flist.AddAfter(targetNode, "insertedAfter") {
		t.Error("AddAfter не удался")
	}

	targetNode, _ = flist.GetByIndex(3)
	if !flist.AddBefore(targetNode, "insertedBefore") {
		t.Error("AddBefore не удался")
	}
}

func TestFList_DeleteOperations(t *testing.T) {
	flist := NewFList()
	flist.Create("first")
	for i := 1; i < 5; i++ {
		flist.AddTail("item" + strconv.Itoa(i))
	}

	initialSize := flist.Size()

	if !flist.DeleteHead() {
		t.Error("DeleteHead не удался")
	}
	if flist.Size() != initialSize-1 {
		t.Errorf("Размер после DeleteHead: ожидалось %d, получено %d", initialSize-1, flist.Size())
	}

	if !flist.DeleteTail() {
		t.Error("DeleteTail не удался")
	}

	if !flist.DeleteData("item2") {
		t.Error("DeleteData не удался для существующего значения")
	}

	if flist.DeleteData("nonexistent") {
		t.Error("DeleteData должен возвращать false для несуществующего значения")
	}

	targetNode, _ := flist.GetByIndex(0)
	if !flist.DeleteAfter(targetNode) {
		t.Error("DeleteAfter не удался")
	}

	targetNode, _ = flist.GetByIndex(1)
	flist.DeleteBefore(targetNode)
}

func TestFList_EdgeCases(t *testing.T) {
	flist := NewFList()

	if flist.DeleteHead() {
		t.Error("DeleteHead на пустом списке должен возвращать false")
	}
	if flist.DeleteTail() {
		t.Error("DeleteTail на пустом списке должен возвращать false")
	}
	if _, ok := flist.GetByIndex(0); ok {
		t.Error("GetByIndex на пустом списке должен возвращать false")
	}

	flist.Create("single")
	if flist.Size() != 1 {
		t.Error("Размер списка с одним элементом должен быть 1")
	}

	if !flist.DeleteHead() {
		t.Error("DeleteHead на списке с одним элементом не удался")
	}
	if flist.Size() != 0 {
		t.Error("Список должен быть пустым после удаления единственного элемента")
	}

	if flist.AddAfter(nil, "value") {
		t.Error("AddAfter с nil должен возвращать false")
	}
	if flist.AddBefore(nil, "value") {
		t.Error("AddBefore с nil должен возвращать false")
	}
}

func TestFList_GetParent(t *testing.T) {
	flist := NewFList()
	flist.Create("first")
	flist.AddTail("second")
	flist.AddTail("third")

	secondNode, _ := flist.GetByIndex(1)
	parent := flist.GetParent(secondNode)
	if parent == nil || parent.GetData() != "first" {
		t.Error("GetParent не удался для среднего узла")
	}

	head := flist.GetHead()
	parent = flist.GetParent(head)
	if parent != nil {
		t.Error("GetParent головы должен возвращать nil")
	}

	nonExistentNode := NewFLNode("nonexistent", nil)
	parent = flist.GetParent(nonExistentNode)
	if parent != nil {
		t.Error("GetParent несуществующего узла должен возвращать nil")
	}
}

func TestFList_AddBeforeEdgeCases(t *testing.T) {
	flist := NewFList()
	flist.Create("middle")

	node, _ := flist.GetByIndex(0)
	if !flist.AddBefore(node, "newHead") {
		t.Error("AddBefore головы должен быть успешным")
	}
	if flist.GetHead().GetData() != "newHead" {
		t.Error("AddBefore головы не обновил голову")
	}
}

func TestFList_DeleteBeforeEdgeCases(t *testing.T) {
	flist := NewFList()
	flist.Create("first")
	flist.AddTail("second")
	flist.AddTail("third")

	head, _ := flist.GetByIndex(0)
	if flist.DeleteBefore(head) {
		t.Error("DeleteBefore головы должен завершиться неудачей")
	}

	thirdNode, _ := flist.GetByIndex(2)
	if !flist.DeleteBefore(thirdNode) {
		t.Error("DeleteBefore должен быть успешным для среднего узла")
	}
}

func TestFList_RandomOperations(t *testing.T) {
	rand.Seed(time.Now().UnixNano())
	flist := NewFList()
	operations := 1000

	for i := 0; i < operations; i++ {
		op := rand.Intn(6)
		switch op {
		case 0:
			if flist.Size() == 0 {
				flist.Create(randomString(5))
			}
		case 1:
			if flist.Size() > 0 {
				flist.AddTail(randomString(5))
			}
		case 2:
			if flist.Size() > 0 {
				flist.AddHead(randomString(5))
			}
		case 3:
			if flist.Size() > 0 {
				flist.DeleteHead()
			}
		case 4:
			if flist.Size() > 0 {
				flist.DeleteTail()
			}
		case 5:
			if flist.Size() > 0 {
				idx := rand.Intn(flist.Size())
				flist.GetByIndex(idx)
			}
		}

		if flist.Size() < 0 {
			t.Errorf("Отрицательный размер после операции %d", i)
		}
	}
}

func TestLList_BasicOperations(t *testing.T) {
	llist := NewLList()

	if !llist.Create("first") {
		t.Error("Create не удался")
	}
	if llist.GetHead() == nil || llist.GetHead().GetData() != "first" {
		t.Error("Create некорректно установил голову")
	}
	if llist.GetTail() == nil || llist.GetTail().GetData() != "first" {
		t.Error("Create некорректно установил хвост")
	}

	for i := 1; i < 10; i++ {
		val := "item" + strconv.Itoa(i)
		if !llist.AddTail(val) {
			t.Errorf("AddTail не удался для %s", val)
		}
	}

	if llist.Size() != 10 {
		t.Errorf("Ожидаемый размер 10, получен %d", llist.Size())
	}

	if llist.GetTail().GetData() != "item9" {
		t.Errorf("Хвост некорректен: ожидалось item9, получено %s", llist.GetTail().GetData())
	}

	for i := 0; i < 10; i++ {
		node, ok := llist.GetByIndex(i)
		expected := "item" + strconv.Itoa(i)
		if i == 0 {
			expected = "first"
		}
		if !ok || node.GetData() != expected {
			t.Errorf("GetByIndex(%d): ожидалось %s, получено %s", i, expected, node.GetData())
		}
	}

	if !llist.AddHead("newHead") {
		t.Error("AddHead не удался")
	}
	if llist.GetHead().GetData() != "newHead" {
		t.Error("AddHead некорректно обновил голову")
	}
}

func TestLList_DeleteOperations(t *testing.T) {
	llist := NewLList()
	llist.Create("first")
	for i := 1; i < 5; i++ {
		llist.AddTail("item" + strconv.Itoa(i))
	}

	initialSize := llist.Size()

	if !llist.DeleteHead() {
		t.Error("DeleteHead не удался")
	}
	if llist.Size() != initialSize-1 {
		t.Errorf("Размер после DeleteHead: ожидалось %d, получено %d", initialSize-1, llist.Size())
	}

	if !llist.DeleteTail() {
		t.Error("DeleteTail не удался")
	}

	if !llist.DeleteData("item2") {
		t.Error("DeleteData не удался для существующего значения")
	}

	if llist.DeleteData("nonexistent") {
		t.Error("DeleteData должен возвращать false для несуществующего значения")
	}

	targetNode, _ := llist.GetByIndex(0)
	if !llist.DeleteAfter(targetNode) {
		t.Error("DeleteAfter не удался")
	}

	targetNode, _ = llist.GetByIndex(1)
	llist.DeleteBefore(targetNode)
}

func TestLList_EdgeCases(t *testing.T) {
	llist := NewLList()

	if llist.DeleteHead() {
		t.Error("DeleteHead на пустом списке должен возвращать false")
	}
	if llist.DeleteTail() {
		t.Error("DeleteTail на пустом списке должен возвращать false")
	}
	if _, ok := llist.GetByIndex(0); ok {
		t.Error("GetByIndex на пустом списке должен возвращать false")
	}

	llist.Create("single")
	if llist.Size() != 1 {
		t.Error("Размер списка с одним элементом должен быть 1")
	}
	if llist.GetHead() != llist.GetTail() {
		t.Error("Голова и хвост должны совпадать для списка с одним элементом")
	}

	if !llist.DeleteHead() {
		t.Error("DeleteHead на списке с одним элементом не удался")
	}
	if llist.Size() != 0 {
		t.Error("Список должен быть пустым после удаления единственного элемента")
	}
	if llist.GetHead() != nil || llist.GetTail() != nil {
		t.Error("Голова и хвост должны быть nil после удаления единственного элемента")
	}
}

func TestLList_AddAfterBeforeEdgeCases(t *testing.T) {
	llist := NewLList()
	llist.Create("first")

	if llist.AddAfter(nil, "value") {
		t.Error("AddAfter с nil должен завершиться неудачей")
	}

	if llist.AddBefore(nil, "value") {
		t.Error("AddBefore с nil должен завершиться неудачей")
	}

	node, _ := llist.GetByIndex(0)
	if !llist.AddAfter(node, "second") {
		t.Error("AddAfter в хвост должен быть успешным")
	}
	if llist.GetTail().GetData() != "second" {
		t.Error("AddAfter не обновил хвост")
	}

	head := llist.GetHead()
	if !llist.AddBefore(head, "newHead") {
		t.Error("AddBefore в голову должен быть успешным")
	}
	if llist.GetHead().GetData() != "newHead" {
		t.Error("AddBefore не обновил голову")
	}
}

func TestLList_DeleteAfterBeforeEdgeCases(t *testing.T) {
	llist := NewLList()
	llist.Create("first")
	llist.AddTail("second")
	llist.AddTail("third")

	if llist.DeleteAfter(nil) {
		t.Error("DeleteAfter с nil должен завершиться неудачей")
	}

	if llist.DeleteBefore(nil) {
		t.Error("DeleteBefore с nil должен завершиться неудачей")
	}

	tail := llist.GetTail()
	if llist.DeleteAfter(tail) {
		t.Error("DeleteAfter в хвосте должен завершиться неудачей")
	}

	head := llist.GetHead()
	if llist.DeleteBefore(head) {
		t.Error("DeleteBefore в голове должен завершиться неудачей")
	}

	first, _ := llist.GetByIndex(0)
	if !llist.DeleteAfter(first) {
		t.Error("DeleteAfter должен быть успешным для среднего узла")
	}
}

func TestLList_RandomOperations(t *testing.T) {
	rand.Seed(time.Now().UnixNano())
	llist := NewLList()
	operations := 1000

	for i := 0; i < operations; i++ {
		op := rand.Intn(7)
		switch op {
		case 0:
			if llist.Size() == 0 {
				llist.Create(randomString(5))
			}
		case 1:
			llist.AddTail(randomString(5))
		case 2:
			llist.AddHead(randomString(5))
		case 3:
			if llist.Size() > 0 {
				llist.DeleteHead()
			}
		case 4:
			if llist.Size() > 0 {
				llist.DeleteTail()
			}
		case 5:
			if llist.Size() > 0 {
				idx := rand.Intn(llist.Size())
				llist.GetByIndex(idx)
			}
		case 6:
			if llist.Size() > 0 {
				val := randomString(5)
				llist.AddTail(val)
				llist.GetByData(val)
			}
		}

		if llist.Size() < 0 {
			t.Errorf("Отрицательный размер после операции %d", i)
		}
	}
}

func TestLList_Setters(t *testing.T) {
	llist := NewLList()

	node1 := NewLLNode("node1", nil, nil)
	node2 := NewLLNode("node2", nil, nil)

	llist.SetHead(node1)
	llist.SetTail(node2)

	if llist.GetHead() != node1 {
		t.Error("SetHead не удался")
	}
	if llist.GetTail() != node2 {
		t.Error("SetTail не удался")
	}
}

func TestLList_GetByData(t *testing.T) {
	llist := NewLList()

	if _, found := llist.GetByData("nonexistent"); found {
		t.Error("GetByData должен возвращать false для пустого списка")
	}

	llist.Create("value1")
	llist.AddTail("value2")
	llist.AddTail("value1")

	node, found := llist.GetByData("value1")
	if !found {
		t.Error("GetByData должен найти существующее значение")
	}
	if node.GetData() != "value1" {
		t.Error("GetByData вернул неверный узел")
	}

	node, found = llist.GetByData("value2")
	if !found || node.GetData() != "value2" {
		t.Error("GetByData должен найти второе значение")
	}

	if _, found := llist.GetByData("nonexistent"); found {
		t.Error("GetByData должен возвращать false для несуществующего значения")
	}
}

func TestLList_AddAfterComplex(t *testing.T) {
	llist := NewLList()
	llist.Create("first")
	llist.AddTail("third")

	first, _ := llist.GetByIndex(0)

	if !llist.AddAfter(first, "second") {
		t.Error("AddAfter должен быть успешным в середине")
	}

	if val, _ := llist.GetByIndex(0); val.GetData() != "first" {
		t.Error("Первый узел некорректен")
	}
	if val, _ := llist.GetByIndex(1); val.GetData() != "second" {
		t.Error("Добавленный узел в некорректной позиции")
	}
	if val, _ := llist.GetByIndex(2); val.GetData() != "third" {
		t.Error("Третий узел некорректен")
	}

	second, _ := llist.GetByIndex(1)
	if second.GetPrevious().GetData() != "first" {
		t.Error("Ссылка Previous некорректна")
	}
	if second.GetNext().GetData() != "third" {
		t.Error("Ссылка Next некорректна")
	}
	if third, _ := llist.GetByIndex(2); third.GetPrevious().GetData() != "second" {
		t.Error("Обратная ссылка некорректна")
	}
}

func TestLList_AddBeforeComplex(t *testing.T) {
	llist := NewLList()
	llist.Create("second")
	llist.AddTail("third")

	second, _ := llist.GetByIndex(0)

	if !llist.AddBefore(second, "first") {
		t.Error("AddBefore должен быть успешным в голове")
	}

	if val, _ := llist.GetByIndex(0); val.GetData() != "first" {
		t.Error("Добавленный узел в некорректной позиции")
	}
	if val, _ := llist.GetByIndex(1); val.GetData() != "second" {
		t.Error("Второй узел перемещен некорректно")
	}

	first, _ := llist.GetByIndex(0)
	if first.GetNext().GetData() != "second" {
		t.Error("Прямая ссылка некорректна")
	}
	if second.GetPrevious().GetData() != "first" {
		t.Error("Обратная ссылка некорректна")
	}
}

func TestLList_DeleteTailSingleElement(t *testing.T) {
	llist := NewLList()
	llist.Create("single")

	if !llist.DeleteTail() {
		t.Error("DeleteTail должен быть успешным для единственного элемента")
	}

	if llist.GetHead() != nil || llist.GetTail() != nil {
		t.Error("Список должен быть пустым после удаления единственного элемента")
	}
	if llist.Size() != 0 {
		t.Error("Размер должен быть 0")
	}
}

func TestLList_DeleteBeforeComplex(t *testing.T) {
	llist := NewLList()
	llist.Create("first")
	llist.AddTail("second")
	llist.AddTail("third")
	llist.AddTail("fourth")

	third, _ := llist.GetByIndex(2)

	if !llist.DeleteBefore(third) {
		t.Error("DeleteBefore должен быть успешным для среднего узла")
	}

	if val, _ := llist.GetByIndex(0); val.GetData() != "first" {
		t.Error("Первый узел некорректен")
	}
	if val, _ := llist.GetByIndex(1); val.GetData() != "third" {
		t.Error("Третий узел должен быть на позиции 1")
	}

	thirdNode, _ := llist.GetByIndex(1)
	if thirdNode.GetPrevious().GetData() != "first" {
		t.Error("Ссылка Previous некорректна")
	}
	if first, _ := llist.GetByIndex(0); first.GetNext().GetData() != "third" {
		t.Error("Прямая ссылка некорректна")
	}
}

func TestStack_BasicOperations(t *testing.T) {
	stack := NewStack()

	if !stack.Create("first") {
		t.Error("Create не удался")
	}
	if stack.GetHead() == nil || stack.GetHead().GetData() != "first" {
		t.Error("Create некорректно установил голову")
	}

	for i := 1; i < 10; i++ {
		val := "item" + strconv.Itoa(i)
		if !stack.Push(val) {
			t.Errorf("Push не удался для %s", val)
		}
	}

	if stack.Size() != 10 {
		t.Errorf("Ожидаемый размер 10, получен %d", stack.Size())
	}

	for i := 9; i >= 0; i-- {
		expected := "item" + strconv.Itoa(i)
		if i == 0 {
			expected = "first"
		}
		val, ok := stack.Pop()
		if !ok || val != expected {
			t.Errorf("Pop(%d): ожидалось %s, получено %s", i, expected, val)
		}
	}

	if !stack.IsEmpty() {
		t.Error("Стек должен быть пустым после извлечения всех элементов")
	}
}

func TestStack_EdgeCases(t *testing.T) {
	stack := NewStack()

	if _, ok := stack.Pop(); ok {
		t.Error("Pop на пустом стеке должен возвращать false")
	}

	if _, ok := stack.Peek(); ok {
		t.Error("Peek на пустом стеке должен возвращать false")
	}

	stack.Create("single")
	if stack.Size() != 1 {
		t.Error("Размер стека должен быть 1")
	}

	if val, ok := stack.Peek(); !ok || val != "single" {
		t.Error("Peek не удался для единственного элемента")
	}

	if val, ok := stack.Pop(); !ok || val != "single" {
		t.Error("Pop не удался для единственного элемента")
	}

	if !stack.IsEmpty() {
		t.Error("Стек должен быть пустым после извлечения единственного элемента")
	}
}

func TestStack_Copy(t *testing.T) {
	stack := NewStack()
	stack.Create("first")
	for i := 1; i < 5; i++ {
		stack.Push("item" + strconv.Itoa(i))
	}

	copyStack := stack.Copy()
	if copyStack.Size() != stack.Size() {
		t.Errorf("Несоответствие размера копии: оригинал=%d, копия=%d", stack.Size(), copyStack.Size())
	}

	stack.Pop()

	if copyStack.Size() == stack.Size() {
		t.Error("Копия должна быть независимой от оригинала")
	}
}

func TestStack_RandomOperations(t *testing.T) {
	rand.Seed(time.Now().UnixNano())
	stack := NewStack()
	operations := 1000

	for i := 0; i < operations; i++ {
		op := rand.Intn(3)
		switch op {
		case 0:
			if stack.Size() == 0 {
				stack.Create(randomString(5))
			}
		case 1:
			stack.Push(randomString(5))
		case 2:
			if stack.Size() > 0 {
				stack.Pop()
			}
		}

		if stack.Size() < 0 {
			t.Errorf("Отрицательный размер после операции %d", i)
		}
	}
}

func TestQueue_BasicOperations(t *testing.T) {
	queue := NewQueue()

	if !queue.Create("first") {
		t.Error("Create не удался")
	}

	for i := 1; i < 10; i++ {
		val := "item" + strconv.Itoa(i)
		if !queue.Push(val) {
			t.Errorf("Push не удался для %s", val)
		}
	}

	if queue.Size() != 10 {
		t.Errorf("Ожидаемый размер 10, получен %d", queue.Size())
	}

	for i := 0; i < 10; i++ {
		expected := "item" + strconv.Itoa(i)
		if i == 0 {
			expected = "first"
		}
		val, ok := queue.Pop()
		if !ok || val != expected {
			t.Errorf("Pop(%d): ожидалось %s, получено %s", i, expected, val)
		}
	}

	if !queue.IsEmpty() {
		t.Error("Очередь должна быть пустой после извлечения всех элементов")
	}
}

func TestQueue_EdgeCases(t *testing.T) {
	queue := NewQueue()

	if _, ok := queue.Pop(); ok {
		t.Error("Pop на пустой очереди должен возвращать false")
	}

	if _, ok := queue.Peek(); ok {
		t.Error("Peek на пустой очереди должен возвращать false")
	}

	queue.Create("single")
	if queue.Size() != 1 {
		t.Error("Размер очереди должен быть 1")
	}

	if val, ok := queue.Peek(); !ok || val != "single" {
		t.Error("Peek не удался для единственного элемента")
	}

	if val, ok := queue.Pop(); !ok || val != "single" {
		t.Error("Pop не удался для единственного элемента")
	}

	if !queue.IsEmpty() {
		t.Error("Очередь должна быть пустой после извлечения единственного элемента")
	}
}

func TestQueue_Copy(t *testing.T) {
	queue := NewQueue()
	queue.Create("first")
	for i := 1; i < 5; i++ {
		queue.Push("item" + strconv.Itoa(i))
	}

	copyQueue := queue.Copy()
	if copyQueue.Size() != queue.Size() {
		t.Errorf("Несоответствие размера копии: оригинал=%d, копия=%d", queue.Size(), copyQueue.Size())
	}

	queue.Pop()

	if copyQueue.Size() == queue.Size() {
		t.Error("Копия должна быть независимой от оригинала")
	}
}

func TestQueue_RandomOperations(t *testing.T) {
	rand.Seed(time.Now().UnixNano())
	queue := NewQueue()
	operations := 1000

	for i := 0; i < operations; i++ {
		op := rand.Intn(3)
		switch op {
		case 0:
			if queue.Size() == 0 {
				queue.Create(randomString(5))
			}
		case 1:
			queue.Push(randomString(5))
		case 2:
			if queue.Size() > 0 {
				queue.Pop()
			}
		}

		if queue.Size() < 0 {
			t.Errorf("Отрицательный размер после операции %d", i)
		}
	}
}

func TestRBTree_BasicOperations(t *testing.T) {
	tree := NewRBTree()

	values := []int{50, 30, 70, 20, 40, 60, 80, 10, 25, 35, 45, 55, 65, 75, 85}
	for i, val := range values {
		if !tree.Add(val) {
			t.Errorf("Add не удался для значения %d", val)
		}
		if tree.Size() != i+1 {
			t.Errorf("Несоответствие размера после добавления %d: ожидалось %d, получено %d", val, i+1, tree.Size())
		}
	}

	for _, val := range values {
		_, found := tree.Find(val)
		if !found {
			t.Errorf("Find не удался для существующего значения %d", val)
		}
	}

	for i, val := range values {
		if !tree.Remove(val) {
			t.Errorf("Remove не удался для значения %d", val)
		}

		expectedSize := len(values) - i - 1
		if tree.Size() != expectedSize {
			t.Errorf("Несоответствие размера после удаления %d: ожидалось %d, получено %d", val, expectedSize, tree.Size())
		}
	}

	if tree.Size() != 0 {
		t.Error("Дерево должно быть пустым после удаления всех элементов")
	}
}

func TestRBTree_DuplicateAdd(t *testing.T) {
	tree := NewRBTree()

	if !tree.Add(10) {
		t.Error("Первый Add должен быть успешным")
	}
	if tree.Size() != 1 {
		t.Error("Размер должен быть 1")
	}

	if tree.Add(10) {
		t.Error("Дублирующий Add должен завершиться неудачей")
	}
	if tree.Size() != 1 {
		t.Error("Размер должен оставаться 1 после дублирующего добавления")
	}
}

func TestRBTree_RemoveNonExistent(t *testing.T) {
	tree := NewRBTree()

	if tree.Remove(10) {
		t.Error("Remove из пустого дерева должен завершиться неудачей")
	}

	tree.Add(10)
	tree.Add(20)
	tree.Add(30)

	if tree.Remove(40) {
		t.Error("Remove несуществующего значения должен завершиться неудачей")
	}
	if tree.Size() != 3 {
		t.Error("Размер должен оставаться 3")
	}
}

func TestRBTree_FindOperations(t *testing.T) {
	tree := NewRBTree()

	if _, found := tree.Find(10); found {
		t.Error("Find в пустом дереве должен возвращать false")
	}

	tree.Add(50)
	tree.Add(30)
	tree.Add(70)
	tree.Add(20)
	tree.Add(40)

	testValues := []int{20, 30, 40, 50, 70}
	for _, val := range testValues {
		node, found := tree.Find(val)
		if !found {
			t.Errorf("Find должен найти значение %d", val)
		}
		if node.GetData() != val {
			t.Errorf("Find вернул неверный узел для значения %d", val)
		}
	}

	nonExistent := []int{10, 25, 35, 45, 60, 80}
	for _, val := range nonExistent {
		if _, found := tree.Find(val); found {
			t.Errorf("Find не должен находить несуществующее значение %d", val)
		}
	}
}

func TestRBTree_Traversals(t *testing.T) {
	tree := NewRBTree()

	if len(tree.InOrder()) != 0 {
		t.Error("InOrder на пустом дереве должен возвращать пустой срез")
	}
	if len(tree.PreOrder()) != 0 {
		t.Error("PreOrder на пустом дереве должен возвращать пустой срез")
	}
	if len(tree.PostOrder()) != 0 {
		t.Error("PostOrder на пустом дереве должен возвращать пустой срез")
	}

	values := []int{4, 2, 6, 1, 3, 5, 7}
	for _, val := range values {
		tree.Add(val)
	}

	inOrder := tree.InOrder()
	if len(inOrder) != len(values) {
		t.Errorf("Несоответствие длины InOrder: ожидалось %d, получено %d", len(values), len(inOrder))
	}
	for i := 1; i < len(inOrder); i++ {
		if inOrder[i] <= inOrder[i-1] {
			t.Error("InOrder должен быть отсортирован по возрастанию")
		}
	}

	preOrder := tree.PreOrder()
	if len(preOrder) != len(values) {
		t.Errorf("Несоответствие длины PreOrder: ожидалось %d, получено %d", len(values), len(preOrder))
	}

	postOrder := tree.PostOrder()
	if len(postOrder) != len(values) {
		t.Errorf("Несоответствие длины PostOrder: ожидалось %d, получено %d", len(values), len(postOrder))
	}
}

func TestRBTree_Height(t *testing.T) {
	tree := NewRBTree()

	if tree.GetHeight() != 0 {
		t.Errorf("Высота пустого дерева должна быть 0, получено %d", tree.GetHeight())
	}

	tree.Add(10)
	if tree.GetHeight() != 1 {
		t.Errorf("Высота дерева с одним элементом должна быть 1, получено %d", tree.GetHeight())
	}

	tree.Add(5)
	tree.Add(15)
	tree.Add(3)
	tree.Add(7)
	tree.Add(12)
	tree.Add(18)

	height := tree.GetHeight()
	if height < 2 || height > 4 {
		t.Errorf("Высота сбалансированного дерева должна быть между 2 и 4, получено %d", height)
	}
}

func TestRBTree_RootColor(t *testing.T) {
	tree := NewRBTree()

	values := []int{10, 5, 15, 3, 7, 12, 18}
	for _, val := range values {
		tree.Add(val)
	}

	root := tree.GetRoot()
	if root == nil {
		t.Error("Корень не должен быть nil")
	}
	if root.GetColor() != BLACK {
		t.Error("Корень всегда должен быть черным")
	}
}

func TestRBTree_Rotations(t *testing.T) {
	tree := NewRBTree()

	if tree.leftRotate(nil) {
		t.Error("leftRotate на nil должен возвращать false")
	}
	if tree.rightRotate(nil) {
		t.Error("rightRotate на nil должен возвращать false")
	}

	tree.Add(10)
	tree.Add(5)
	tree.Add(15)

	root := tree.GetRoot()
	if root == nil {
		t.Fatal("Корень не должен быть nil")
	}

	leftChild := root.GetLeft()
	if leftChild != nil && tree.leftRotate(leftChild) {
		t.Error("leftRotate на узле без правого потомка должен завершиться неудачей")
	}

	rightChild := root.GetRight()
	if rightChild != nil && tree.rightRotate(rightChild) {
		t.Error("rightRotate на узле без левого потомка должен завершиться неудачей")
	}
}

func TestRBTree_SetRoot(t *testing.T) {
	tree := NewRBTree()

	newRoot := NewRBNode(10, BLACK, nil, nil, nil)
	tree.SetRoot(newRoot)

	if tree.GetRoot() != newRoot {
		t.Error("SetRoot не удался")
	}
	if tree.Size() != 0 {
		t.Error("Размер не должен учитывать SetRoot")
	}
}

func TestRBTree_RightRotate(t *testing.T) {
	tree := NewRBTree()

	if tree.rightRotate(nil) {
		t.Error("rightRotate на nil должен возвращать false")
	}

	node3 := NewRBNode(3, BLACK, nil, nil, nil)
	node1 := NewRBNode(1, RED, node3, nil, nil)
	node5 := NewRBNode(5, RED, node3, nil, nil)
	node3.SetLeft(node1)
	node3.SetRight(node5)

	tree.SetRoot(node3)

	if tree.rightRotate(node5) {
		t.Error("rightRotate на узле без левого потомка должен завершиться неудачей")
	}

	if !tree.rightRotate(node3) {
		t.Error("rightRotate должен быть успешным")
	}

	root := tree.GetRoot()
	if root == nil || root.GetData() != 1 {
		t.Error("Корень должен быть 1 после правого вращения")
	}
	if root.GetRight() == nil || root.GetRight().GetData() != 3 {
		t.Error("Правый потомок корня должен быть 3")
	}
	if root.GetRight().GetRight() == nil || root.GetRight().GetRight().GetData() != 5 {
		t.Error("Правый-правый потомок должен быть 5")
	}

	if root.GetRight().GetParent() != root {
		t.Error("Ссылка на родителя некорректна после вращения")
	}
	if root.GetRight().GetRight().GetParent() != root.GetRight() {
		t.Error("Ссылка на родителя для потомка некорректна")
	}
}

func TestRBTree_DeleteFixComplex(t *testing.T) {
	tree := NewRBTree()

	root := NewRBNode(50, BLACK, nil, nil, nil)
	node30 := NewRBNode(30, RED, root, nil, nil)
	node70 := NewRBNode(70, BLACK, root, nil, nil)
	root.SetLeft(node30)
	root.SetRight(node70)

	tree.SetRoot(root)
	tree.size = 3

	tree.Remove(70)

	tree2 := NewRBTree()

	values := []int{41, 38, 31, 12, 19, 8}
	for _, val := range values {
		tree2.Add(val)
	}

	tree2.Remove(8)
	tree2.Remove(12)
	tree2.Remove(19)

	if tree2.GetRoot().GetColor() != BLACK {
		t.Error("Корень должен быть черным")
	}

	root2 := tree2.GetRoot()
	if root2 != nil {
		checkRedBlackProperties(t, root2)
	}
}

func TestRBTree_DeleteFixCase3(t *testing.T) {
	tree := NewRBTree()

	root := NewRBNode(50, BLACK, nil, nil, nil)
	node30 := NewRBNode(30, BLACK, root, nil, nil)
	node70 := NewRBNode(70, BLACK, root, nil, nil)
	root.SetLeft(node30)
	root.SetRight(node70)

	tree.SetRoot(root)
	tree.size = 3

	tree.Remove(70)

	if tree.GetRoot() == nil {
		t.Error("Корень не должен быть nil")
	}
}

func TestRBTree_DeleteFixCase4(t *testing.T) {
	tree := NewRBTree()

	values := []int{50, 30, 70, 20, 40, 60, 80, 10, 25, 35, 45, 55, 65, 75, 85}
	for _, val := range values {
		tree.Add(val)
	}

	tree.Remove(10)
	tree.Remove(20)
	tree.Remove(25)
	tree.Remove(30)

	if tree.GetRoot().GetColor() != BLACK {
		t.Error("Корень должен быть черным")
	}
	checkRedBlackProperties(t, tree.GetRoot())
}

func TestRBTree_DeleteFixOtherBranch(t *testing.T) {
	tree := NewRBTree()

	values := []int{50, 70, 30, 80, 60, 20, 40, 10, 25, 35, 45}
	for _, val := range values {
		tree.Add(val)
	}

	tree.Remove(10)
	tree.Remove(20)
	tree.Remove(25)

	tree.Remove(80)
	tree.Remove(70)

	root := tree.GetRoot()
	if root == nil {
		t.Error("Корень не должен быть nil")
	}
	if root.GetColor() != BLACK {
		t.Error("Корень должен быть черным")
	}
	checkRedBlackProperties(t, root)
}

func TestRBTree_DeleteRootScenarios(t *testing.T) {
	tree := NewRBTree()

	tree.Add(50)
	if !tree.Remove(50) {
		t.Error("Должна быть возможность удалить корень")
	}
	if tree.Size() != 0 {
		t.Error("Дерево должно быть пустым")
	}
	if tree.GetRoot() != nil {
		t.Error("Корень должен быть nil после удаления")
	}

	tree.Add(50)
	tree.Add(30)
	if !tree.Remove(50) {
		t.Error("Должна быть возможность удалить корень с потомком")
	}
	if tree.Size() != 1 {
		t.Error("Дерево должно иметь 1 элемент")
	}
	if tree.GetRoot().GetData() != 30 {
		t.Error("Новый корень должен быть 30")
	}
	if tree.GetRoot().GetColor() != BLACK {
		t.Error("Корень должен быть черным")
	}

	tree = NewRBTree()
	tree.Add(50)
	tree.Add(30)
	tree.Add(70)
	if !tree.Remove(50) {
		t.Error("Должна быть возможность удалить корень с двумя потомками")
	}
	if tree.Size() != 2 {
		t.Error("Дерево должно иметь 2 элемента")
	}
}

func TestRBTree_DeleteNodeWithTwoChildren(t *testing.T) {
	tree := NewRBTree()

	tree.Add(50)
	tree.Add(30)
	tree.Add(70)
	tree.Add(60)
	tree.Add(80)

	if !tree.Remove(70) {
		t.Error("Должна быть возможность удалить узел с двумя потомками")
	}

	if _, found := tree.Find(70); found {
		t.Error("70 должен быть удален")
	}

	for _, val := range []int{30, 50, 60, 80} {
		if _, found := tree.Find(val); !found {
			t.Errorf("%d должен оставаться в дереве", val)
		}
	}

	checkRedBlackProperties(t, tree.GetRoot())
}

func TestRBTree_TransplantScenarios(t *testing.T) {
	tree := NewRBTree()

	tree.Add(50)
	tree.Add(30)
	tree.Add(70)

	if !tree.Remove(50) {
		t.Error("Не удалось удалить корень")
	}

	tree = NewRBTree()
	tree.Add(50)
	tree.Add(30)
	tree.Add(70)
	tree.Add(20)

	if !tree.Remove(30) {
		t.Error("Не удалось удалить левого потомка")
	}

	tree = NewRBTree()
	tree.Add(50)
	tree.Add(30)
	tree.Add(70)
	tree.Add(80)

	if !tree.Remove(70) {
		t.Error("Не удалось удалить правого потомка")
	}
}

func TestRBTree_DeleteFixNilX(t *testing.T) {
	tree := NewRBTree()

	root := NewRBNode(50, BLACK, nil, nil, nil)
	node30 := NewRBNode(30, RED, root, nil, nil)
	node70 := NewRBNode(70, BLACK, root, nil, nil)
	root.SetLeft(node30)
	root.SetRight(node70)

	tree.SetRoot(root)
	tree.size = 3

	if !tree.Remove(30) {
		t.Error("Не удалось удалить красный лист")
	}

	if !tree.Remove(70) {
		t.Error("Не удалось удалить черный лист")
	}

	if tree.GetRoot() == nil {
		t.Error("Корень не должен быть nil")
	}
}

func TestRBTree_TreeMinimum(t *testing.T) {
	tree := NewRBTree()

	if tree.treeMinimum(nil) != nil {
		t.Error("treeMinimum от nil должен возвращать nil")
	}

	tree.Add(50)
	tree.Add(30)
	tree.Add(70)
	tree.Add(20)
	tree.Add(40)
	tree.Add(60)
	tree.Add(80)

	root, _ := tree.Find(50)
	if root == nil {
		t.Fatal("Корень не найден")
	}

	minNode := tree.treeMinimum(root)
	if minNode == nil || minNode.GetData() != 20 {
		t.Error("Минимум дерева должен быть 20")
	}

	rightChild, _ := tree.Find(70)
	minRight := tree.treeMinimum(rightChild)
	if minRight == nil || minRight.GetData() != 60 {
		t.Error("Минимум правого поддерева должен быть 60")
	}
}

func TestRBTree_DeleteFixLeftCase1(t *testing.T) {
	tree := NewRBTree()

	root := NewRBNode(50, BLACK, nil, nil, nil)
	node30 := NewRBNode(30, BLACK, root, nil, nil)
	node70 := NewRBNode(70, RED, root, nil, nil)
	node60 := NewRBNode(60, BLACK, node70, nil, nil)
	node80 := NewRBNode(80, BLACK, node70, nil, nil)

	root.SetLeft(node30)
	root.SetRight(node70)
	node70.SetLeft(node60)
	node70.SetRight(node80)

	tree.SetRoot(root)
	tree.size = 5

	if !tree.Remove(30) {
		t.Error("Не удалось удалить 30")
	}

	if tree.GetRoot().GetColor() != BLACK {
		t.Error("Корень должен быть черным")
	}
	checkBasicRBProperties(t, tree.GetRoot())
}

func TestRBTree_DeleteFixLeftCase2(t *testing.T) {
	tree := NewRBTree()

	root := NewRBNode(50, BLACK, nil, nil, nil)
	node30 := NewRBNode(30, BLACK, root, nil, nil)
	node70 := NewRBNode(70, BLACK, root, nil, nil)

	root.SetLeft(node30)
	root.SetRight(node70)

	tree.SetRoot(root)
	tree.size = 3

	if !tree.Remove(30) {
		t.Error("Не удалось удалить 30")
	}

	checkBasicRBProperties(t, tree.GetRoot())
}

func TestRBTree_DeleteFixLeftCase3(t *testing.T) {
	tree := NewRBTree()

	root := NewRBNode(50, BLACK, nil, nil, nil)
	node30 := NewRBNode(30, BLACK, root, nil, nil)
	node70 := NewRBNode(70, BLACK, root, nil, nil)
	node65 := NewRBNode(65, RED, node70, nil, nil)

	root.SetLeft(node30)
	root.SetRight(node70)
	node70.SetLeft(node65)

	tree.SetRoot(root)
	tree.size = 4

	if !tree.Remove(30) {
		t.Error("Не удалось удалить 30")
	}

	checkBasicRBProperties(t, tree.GetRoot())
}

func TestRBTree_DeleteFixLeftCase4(t *testing.T) {
	tree := NewRBTree()

	root := NewRBNode(50, BLACK, nil, nil, nil)
	node30 := NewRBNode(30, BLACK, root, nil, nil)
	node70 := NewRBNode(70, BLACK, root, nil, nil)
	node80 := NewRBNode(80, RED, node70, nil, nil)

	root.SetLeft(node30)
	root.SetRight(node70)
	node70.SetRight(node80)

	tree.SetRoot(root)
	tree.size = 4

	if !tree.Remove(30) {
		t.Error("Не удалось удалить 30")
	}

	checkBasicRBProperties(t, tree.GetRoot())
}

func TestRBTree_DeleteFixRightCase1(t *testing.T) {
	tree := NewRBTree()

	root := NewRBNode(50, BLACK, nil, nil, nil)
	node30 := NewRBNode(30, RED, root, nil, nil)
	node70 := NewRBNode(70, BLACK, root, nil, nil)
	node20 := NewRBNode(20, BLACK, node30, nil, nil)
	node40 := NewRBNode(40, BLACK, node30, nil, nil)

	root.SetLeft(node30)
	root.SetRight(node70)
	node30.SetLeft(node20)
	node30.SetRight(node40)

	tree.SetRoot(root)
	tree.size = 5

	if !tree.Remove(70) {
		t.Error("Не удалось удалить 70")
	}

	checkBasicRBProperties(t, tree.GetRoot())
}

func TestRBTree_DeleteFixRightCase2(t *testing.T) {
	tree := NewRBTree()

	root := NewRBNode(50, BLACK, nil, nil, nil)
	node30 := NewRBNode(30, BLACK, root, nil, nil)
	node70 := NewRBNode(70, BLACK, root, nil, nil)

	root.SetLeft(node30)
	root.SetRight(node70)

	tree.SetRoot(root)
	tree.size = 3

	if !tree.Remove(70) {
		t.Error("Не удалось удалить 70")
	}

	checkBasicRBProperties(t, tree.GetRoot())
}

func TestRBTree_DeleteFixRightCase3(t *testing.T) {
	tree := NewRBTree()

	root := NewRBNode(50, BLACK, nil, nil, nil)
	node30 := NewRBNode(30, BLACK, root, nil, nil)
	node70 := NewRBNode(70, BLACK, root, nil, nil)
	node75 := NewRBNode(75, RED, node70, nil, nil)

	root.SetLeft(node30)
	root.SetRight(node70)
	node70.SetRight(node75)

	tree.SetRoot(root)
	tree.size = 4

	if !tree.Remove(70) {
		t.Error("Не удалось удалить 70")
	}

	checkBasicRBProperties(t, tree.GetRoot())
}

func TestRBTree_DeleteFixRightCase4(t *testing.T) {
	tree := NewRBTree()

	root := NewRBNode(50, BLACK, nil, nil, nil)
	node30 := NewRBNode(30, BLACK, root, nil, nil)
	node70 := NewRBNode(70, BLACK, root, nil, nil)
	node65 := NewRBNode(65, RED, node70, nil, nil)

	root.SetLeft(node30)
	root.SetRight(node70)
	node70.SetLeft(node65)

	tree.SetRoot(root)
	tree.size = 4

	if !tree.Remove(70) {
		t.Error("Не удалось удалить 70")
	}

	checkBasicRBProperties(t, tree.GetRoot())
}

func TestRBTree_DeleteFixNilSibling(t *testing.T) {
	tree := NewRBTree()

	root := NewRBNode(50, BLACK, nil, nil, nil)
	node30 := NewRBNode(30, BLACK, root, nil, nil)
	root.SetLeft(node30)

	tree.SetRoot(root)
	tree.size = 2

	if !tree.Remove(30) {
		t.Error("Не удалось удалить 30")
	}

	if tree.GetRoot().GetData() != 50 {
		t.Error("Корень должен быть 50")
	}
	if tree.GetRoot().GetColor() != BLACK {
		t.Error("Корень должен быть черным")
	}
}

func TestRBTree_DeleteFixXBecomesRoot(t *testing.T) {
	tree := NewRBTree()
	tree.Add(50)
	tree.Add(30)

	if !tree.Remove(50) {
		t.Error("Не удалось удалить 50")
	}

	if tree.GetRoot() == nil || tree.GetRoot().GetData() != 30 {
		t.Error("Новый корень должен быть 30")
	}
	if tree.GetRoot().GetColor() != BLACK {
		t.Error("Корень должен быть черным")
	}
}

func TestRBTree_DeleteFixLoopExitConditions(t *testing.T) {
	tree := NewRBTree()
	tree.Add(50)
	tree.Add(30)
	tree.Add(70)

	if !tree.Remove(30) {
		t.Error("Не удалось удалить 30")
	}

	tree2 := NewRBTree()
	tree2.Add(50)
	tree2.Add(30)

	if !tree2.Remove(30) {
		t.Error("Не удалось удалить 30")
	}

	checkBasicRBProperties(t, tree.GetRoot())
	checkBasicRBProperties(t, tree2.GetRoot())
}

func TestRBTree_ComprehensiveDeleteScenarios(t *testing.T) {
	rand.Seed(time.Now().UnixNano())
	testCases := []struct {
		name    string
		values  []int
		removes []int
	}{
		{
			name:    "Простая последовательность удалений",
			values:  []int{50, 30, 70, 20, 40, 60, 80},
			removes: []int{20, 40, 60, 80, 30, 70, 50},
		},
		{
			name:    "Случайное удаление",
			values:  []int{50, 30, 70, 20, 40, 60, 80, 10, 25, 35, 45, 55, 65, 75, 85},
			removes: []int{10, 85, 25, 75, 35, 65, 45, 55},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tree := NewRBTree()

			for _, val := range tc.values {
				tree.Add(val)
			}

			if tree.GetRoot() == nil {
				t.Fatal("Корень nil после добавления значений")
			}
			if tree.GetRoot().GetColor() != BLACK {
				t.Error("Корень не черный")
			}

			for _, val := range tc.removes {
				if !tree.Remove(val) {
					t.Errorf("Не удалось удалить %d", val)
				}

				checkBasicRBProperties(t, tree.GetRoot())

				if _, found := tree.Find(val); found {
					t.Errorf("Значение %d должно быть удалено, но было найдено", val)
				}
			}

			if tree.GetRoot() != nil {
				checkBasicRBProperties(t, tree.GetRoot())
			}
		})
	}
}

func TestRBTree_DeleteFix_EdgeCoverage(t *testing.T) {
	rand.Seed(time.Now().UnixNano())

	t.Run("WNilAfterRotation_LeftSide", func(t *testing.T) {
		tree := NewRBTree()

		root := NewRBNode(50, BLACK, nil, nil, nil)
		node30 := NewRBNode(30, BLACK, root, nil, nil)
		node70 := NewRBNode(70, RED, root, nil, nil)
		node60 := NewRBNode(60, BLACK, node70, nil, nil)

		root.SetLeft(node30)
		root.SetRight(node70)
		node70.SetLeft(node60)

		tree.SetRoot(root)
		tree.size = 4

		if !tree.Remove(30) {
			t.Error("Не удалось удалить 30")
		}
		checkBasicRBProperties(t, tree.GetRoot())
	})

	t.Run("WNilAfterRotation_RightSide", func(t *testing.T) {
		tree := NewRBTree()

		root := NewRBNode(50, BLACK, nil, nil, nil)
		node30 := NewRBNode(30, RED, root, nil, nil)
		node70 := NewRBNode(70, BLACK, root, nil, nil)
		node40 := NewRBNode(40, BLACK, node30, nil, nil)

		root.SetLeft(node30)
		root.SetRight(node70)
		node30.SetRight(node40)

		tree.SetRoot(root)
		tree.size = 4

		if !tree.Remove(70) {
			t.Error("Не удалось удалить 70")
		}
		checkBasicRBProperties(t, tree.GetRoot())
	})

	t.Run("AllBlackConditionCombinations", func(t *testing.T) {
		t.Run("BothChildrenNil", func(t *testing.T) {
			tree := NewRBTree()

			root := NewRBNode(50, BLACK, nil, nil, nil)
			node30 := NewRBNode(30, BLACK, root, nil, nil)
			node70 := NewRBNode(70, BLACK, root, nil, nil)

			root.SetLeft(node30)
			root.SetRight(node70)

			tree.SetRoot(root)
			tree.size = 3

			if !tree.Remove(30) {
				t.Error("Не удалось удалить 30")
			}
			checkBasicRBProperties(t, tree.GetRoot())
		})

		t.Run("LeftBlackChildRightNil", func(t *testing.T) {
			tree := NewRBTree()

			root := NewRBNode(50, BLACK, nil, nil, nil)
			node30 := NewRBNode(30, BLACK, root, nil, nil)
			node70 := NewRBNode(70, BLACK, root, nil, nil)
			node65 := NewRBNode(65, BLACK, node70, nil, nil)

			root.SetLeft(node30)
			root.SetRight(node70)
			node70.SetLeft(node65)

			tree.SetRoot(root)
			tree.size = 4

			if !tree.Remove(30) {
				t.Error("Не удалось удалить 30")
			}
			checkBasicRBProperties(t, tree.GetRoot())
		})

		t.Run("LeftNilRightBlackChild", func(t *testing.T) {
			tree := NewRBTree()

			root := NewRBNode(50, BLACK, nil, nil, nil)
			node30 := NewRBNode(30, BLACK, root, nil, nil)
			node70 := NewRBNode(70, BLACK, root, nil, nil)
			node75 := NewRBNode(75, BLACK, node70, nil, nil)

			root.SetLeft(node30)
			root.SetRight(node70)
			node70.SetRight(node75)

			tree.SetRoot(root)
			tree.size = 4

			if !tree.Remove(30) {
				t.Error("Не удалось удалить 30")
			}
			checkBasicRBProperties(t, tree.GetRoot())
		})

		t.Run("LeftRedRightBlack", func(t *testing.T) {
			tree := NewRBTree()

			root := NewRBNode(50, BLACK, nil, nil, nil)
			node30 := NewRBNode(30, BLACK, root, nil, nil)
			node70 := NewRBNode(70, BLACK, root, nil, nil)
			node65 := NewRBNode(65, RED, node70, nil, nil)
			node75 := NewRBNode(75, BLACK, node70, nil, nil)

			root.SetLeft(node30)
			root.SetRight(node70)
			node70.SetLeft(node65)
			node70.SetRight(node75)

			tree.SetRoot(root)
			tree.size = 5

			if !tree.Remove(30) {
				t.Error("Не удалось удалить 30")
			}
			checkBasicRBProperties(t, tree.GetRoot())
		})

		t.Run("LeftBlackRightRed", func(t *testing.T) {
			tree := NewRBTree()

			root := NewRBNode(50, BLACK, nil, nil, nil)
			node30 := NewRBNode(30, BLACK, root, nil, nil)
			node70 := NewRBNode(70, BLACK, root, nil, nil)
			node65 := NewRBNode(65, BLACK, node70, nil, nil)
			node75 := NewRBNode(75, RED, node70, nil, nil)

			root.SetLeft(node30)
			root.SetRight(node70)
			node70.SetLeft(node65)
			node70.SetRight(node75)

			tree.SetRoot(root)
			tree.size = 5

			if !tree.Remove(30) {
				t.Error("Не удалось удалить 30")
			}
			checkBasicRBProperties(t, tree.GetRoot())
		})
	})

	t.Run("ElseBranchRightBlackCondition", func(t *testing.T) {
		tree := NewRBTree()

		root := NewRBNode(50, BLACK, nil, nil, nil)
		node30 := NewRBNode(30, BLACK, root, nil, nil)
		node70 := NewRBNode(70, BLACK, root, nil, nil)
		node65 := NewRBNode(65, RED, node70, nil, nil)

		root.SetLeft(node30)
		root.SetRight(node70)
		node70.SetLeft(node65)

		tree.SetRoot(root)
		tree.size = 4

		if !tree.Remove(30) {
			t.Error("Не удалось удалить 30")
		}
		checkBasicRBProperties(t, tree.GetRoot())
	})

	t.Run("ElseBranchLeftBlackCondition", func(t *testing.T) {
		tree := NewRBTree()

		root := NewRBNode(50, BLACK, nil, nil, nil)
		node30 := NewRBNode(30, BLACK, root, nil, nil)
		node70 := NewRBNode(70, BLACK, root, nil, nil)
		node35 := NewRBNode(35, RED, node30, nil, nil)

		root.SetLeft(node30)
		root.SetRight(node70)
		node30.SetRight(node35)

		tree.SetRoot(root)
		tree.size = 4

		if !tree.Remove(70) {
			t.Error("Не удалось удалить 70")
		}
		checkBasicRBProperties(t, tree.GetRoot())
	})

	t.Run("WNilAtStart", func(t *testing.T) {
		tree := NewRBTree()

		root := NewRBNode(50, BLACK, nil, nil, nil)
		node30 := NewRBNode(30, BLACK, root, nil, nil)
		root.SetLeft(node30)

		tree.SetRoot(root)
		tree.size = 2

		if !tree.Remove(30) {
			t.Error("Не удалось удалить 30")
		}
		checkBasicRBProperties(t, tree.GetRoot())
	})

	t.Run("MultipleLoopIterations", func(t *testing.T) {
		tree := NewRBTree()

		values := []int{100, 50, 150, 25, 75, 125, 175, 12, 37, 63, 87, 112, 137, 162, 187}

		for _, val := range values {
			tree.Add(val)
		}

		removals := []int{12, 37, 25, 63, 87, 75, 50}

		for _, val := range removals {
			if !tree.Remove(val) {
				t.Errorf("Не удалось удалить %d", val)
			}
			checkBasicRBProperties(t, tree.GetRoot())
		}
	})

	t.Run("XBecomesNilMidLoop", func(t *testing.T) {
		tree := NewRBTree()

		root := NewRBNode(50, BLACK, nil, nil, nil)
		node30 := NewRBNode(30, BLACK, root, nil, nil)
		node70 := NewRBNode(70, BLACK, root, nil, nil)
		node20 := NewRBNode(20, RED, node30, nil, nil)
		node40 := NewRBNode(40, RED, node30, nil, nil)
		node60 := NewRBNode(60, BLACK, node70, nil, nil)
		node80 := NewRBNode(80, BLACK, node70, nil, nil)

		root.SetLeft(node30)
		root.SetRight(node70)
		node30.SetLeft(node20)
		node30.SetRight(node40)
		node70.SetLeft(node60)
		node70.SetRight(node80)

		tree.SetRoot(root)
		tree.size = 7

		if !tree.Remove(20) {
			t.Error("Не удалось удалить 20")
		}

		if !tree.Remove(40) {
			t.Error("Не удалось удалить 40")
		}

		if !tree.Remove(30) {
			t.Error("Не удалось удалить 30")
		}

		checkBasicRBProperties(t, tree.GetRoot())
	})
}

func TestRBTree_DeleteFix_VerySpecificCase(t *testing.T) {
	tree := NewRBTree()

	root := NewRBNode(100, BLACK, nil, nil, nil)
	node50 := NewRBNode(50, BLACK, root, nil, nil)
	node150 := NewRBNode(150, RED, root, nil, nil)
	node130 := NewRBNode(130, BLACK, node150, nil, nil)
	node170 := NewRBNode(170, BLACK, node150, nil, nil)
	node125 := NewRBNode(125, RED, node130, nil, nil)

	root.SetLeft(node50)
	root.SetRight(node150)
	node150.SetLeft(node130)
	node150.SetRight(node170)
	node130.SetLeft(node125)

	tree.SetRoot(root)
	tree.size = 6

	if !tree.Remove(50) {
		t.Error("Не удалось удалить 50")
	}

	checkBasicRBProperties(t, tree.GetRoot())

	if tree.GetRoot() != nil {
		rootVal := tree.GetRoot().GetData()
		if !tree.Remove(rootVal) {
			t.Errorf("Не удалось удалить корень %d", rootVal)
		}
		checkBasicRBProperties(t, tree.GetRoot())
	}
}

func TestRBTree_DeleteFix_ExhaustivePathCoverage(t *testing.T) {
	rand.Seed(time.Now().UnixNano())

	for testIteration := 0; testIteration < 100; testIteration++ {
		tree := NewRBTree()

		nodes := make([]int, 0)
		for i := 0; i < 50; i++ {
			val := rand.Intn(1000)
			if tree.Add(val) {
				nodes = append(nodes, val)
			}
		}

		rand.Shuffle(len(nodes), func(i, j int) {
			nodes[i], nodes[j] = nodes[j], nodes[i]
		})

		for _, val := range nodes {
			if !tree.Remove(val) {
				t.Errorf("Итерация %d: Не удалось удалить %d", testIteration, val)
			}

			if tree.GetRoot() != nil {
				checkBasicRBProperties(t, tree.GetRoot())
			}
		}

		if tree.Size() != 0 {
			t.Errorf("Итерация %d: Дерево должно быть пустым, размер = %d", testIteration, tree.Size())
		}
	}
}

func TestRBTree_RandomOperations(t *testing.T) {
	rand.Seed(time.Now().UnixNano())
	tree := NewRBTree()
	operations := 1000

	for i := 0; i < operations; i++ {
		op := rand.Intn(4)
		val := rand.Intn(10000)

		switch op {
		case 0:
			tree.Add(val)
		case 1:
			tree.Find(val)
		case 2:
			tree.Remove(val)
		case 3:
			if tree.Size() > 0 {
				tree.InOrder()
				tree.PreOrder()
				tree.PostOrder()
			}
		}

		if root := tree.GetRoot(); root != nil && root.GetColor() != BLACK {
			t.Errorf("Корень не черный после операции %d", i)
		}
	}
}

func TestRBTree_StressTest(t *testing.T) {
	rand.Seed(time.Now().UnixNano())
	tree := NewRBTree()
	const operations = 5000

	for i := 0; i < operations; i++ {
		tree.Add(rand.Intn(100000))
	}

	for i := 0; i < operations/2; i++ {
		tree.Remove(rand.Intn(100000))
	}

	checkBasicRBProperties(t, tree.GetRoot())
}

func TestHashTableChain_BasicOperations(t *testing.T) {
	hash := NewHashTableChain(10)

	if !hash.Insert("key1", "value1") {
		t.Error("Insert не удался")
	}
	if !hash.Insert("key2", "value2") {
		t.Error("Insert не удался")
	}

	if val, found := hash.Find("key1"); !found || val != "value1" {
		t.Error("Find не удался для key1")
	}

	if !hash.Insert("key1", "newvalue1") {
		t.Error("Update не удался")
	}
	if val, found := hash.Find("key1"); !found || val != "newvalue1" {
		t.Error("Проверка обновления не удалась")
	}

	if !hash.Remove("key2") {
		t.Error("Remove не удался")
	}

	if _, found := hash.Find("key2"); found {
		t.Error("Key2 не должен быть найден после удаления")
	}
}

func TestHashTableChain_Collisions(t *testing.T) {
	hash := NewHashTableChain(2)

	keys := []string{"key1", "key2", "key3", "key4"}
	for i, key := range keys {
		value := "value" + strconv.Itoa(i+1)
		if !hash.Insert(key, value) {
			t.Errorf("Insert не удался для %s", key)
		}
	}

	for i, key := range keys {
		expected := "value" + strconv.Itoa(i+1)
		if val, found := hash.Find(key); !found || val != expected {
			t.Errorf("Find не удался для %s, ожидалось %s, получено %s", key, expected, val)
		}
	}

	if !hash.Remove("key2") {
		t.Error("Remove из цепочки не удался")
	}

	if _, found := hash.Find("key1"); !found {
		t.Error("key1 должен существовать")
	}
	if _, found := hash.Find("key3"); !found {
		t.Error("key3 должен существовать")
	}
	if _, found := hash.Find("key4"); !found {
		t.Error("key4 должен существовать")
	}
}

func TestHashTableChain_EdgeCases(t *testing.T) {
	hash := NewHashTableChain(5)

	if _, found := hash.Find("nonexistent"); found {
		t.Error("Find должен возвращать false для несуществующего ключа")
	}

	if hash.Remove("nonexistent") {
		t.Error("Remove должен возвращать false для несуществующего ключа")
	}

	if !hash.Insert("test", "value1") {
		t.Error("Insert должен быть успешным")
	}
	if !hash.Remove("test") {
		t.Error("Remove должен быть успешным")
	}
	if hash.Remove("test") {
		t.Error("Remove должен завершиться неудачей после удаления ключа")
	}
	if !hash.Insert("test", "value2") {
		t.Error("Insert после удаления должен быть успешным")
	}
}

func TestHashTableChain_GetStats(t *testing.T) {
	hash := NewHashTableChain(10)

	tableSize, totalElements, chainLengths := hash.GetStats()
	if tableSize != 10 {
		t.Errorf("Размер таблицы должен быть 10, получено %d", tableSize)
	}
	if totalElements != 0 {
		t.Errorf("Общее количество элементов должно быть 0, получено %d", totalElements)
	}
	if len(chainLengths) != 10 {
		t.Errorf("Размер массива длин цепочек должен быть 10, получено %d", len(chainLengths))
	}

	hash.Insert("key1", "value1")
	hash.Insert("key2", "value2")
	hash.Insert("key3", "value3")

	_, totalElements, _ = hash.GetStats()
	if totalElements != 3 {
		t.Errorf("Общее количество элементов должно быть 3, получено %d", totalElements)
	}
}

func TestHashTableChain_Copy(t *testing.T) {
	hash := NewHashTableChain(5)
	hash.Insert("key1", "value1")
	hash.Insert("key2", "value2")
	hash.Insert("key3", "value3")

	copyHash := hash.Copy()
	if copyHash.GetSize() != hash.GetSize() {
		t.Errorf("Несоответствие размера копии: оригинал=%d, копия=%d", hash.GetSize(), copyHash.GetSize())
	}

	hash.Insert("key1", "modified")

	if val, found := copyHash.Find("key1"); !found || val != "value1" {
		t.Error("Копия должна быть независимой от оригинала")
	}

	copyHash.Insert("key4", "value4")

	if _, found := hash.Find("key4"); found {
		t.Error("Оригинал не должен иметь key4")
	}
}

func TestHashTableChain_RandomOperations(t *testing.T) {
	rand.Seed(time.Now().UnixNano())
	hash := NewHashTableChain(50)
	operations := 1000

	for i := 0; i < operations; i++ {
		op := rand.Intn(4)
		key := randomKey()
		value := randomValue()

		switch op {
		case 0:
			hash.Insert(key, value)
		case 1:
			hash.Find(key)
		case 2:
			hash.Remove(key)
		case 3:
			hash.Insert(key, value)
		}
	}
}

func TestHashTableChain_StressTest(t *testing.T) {
	rand.Seed(time.Now().UnixNano())
	hash := NewHashTableChain(100)
	const operations = 10000

	keys := make([]string, operations)
	for i := 0; i < operations; i++ {
		keys[i] = randomKey()
	}

	for i := 0; i < operations; i++ {
		hash.Insert(keys[i], randomValue())
	}

	for i := 0; i < operations; i++ {
		hash.Find(keys[i])
	}

	for i := 0; i < operations/2; i++ {
		hash.Remove(keys[i])
	}
}

func TestHashTableFree_BasicOperations(t *testing.T) {
	hash := NewHashTableFree(10)

	if !hash.Insert("key1", "value1") {
		t.Error("Insert не удался")
	}
	if !hash.Insert("key2", "value2") {
		t.Error("Insert не удался")
	}

	if val, found := hash.Find("key1"); !found || val != "value1" {
		t.Error("Find не удался для key1")
	}

	if !hash.Insert("key1", "newvalue1") {
		t.Error("Update не удался")
	}
	if val, found := hash.Find("key1"); !found || val != "newvalue1" {
		t.Error("Проверка обновления не удалась")
	}

	if !hash.Remove("key2") {
		t.Error("Remove не удался")
	}

	if _, found := hash.Find("key2"); found {
		t.Error("Key2 не должен быть найден после удаления")
	}
}

func TestHashTableFree_CollisionsAndProbing(t *testing.T) {
	hash := NewHashTableFree(3)

	if !hash.Insert("key1", "value1") {
		t.Error("Insert key1 не удался")
	}
	if !hash.Insert("key2", "value2") {
		t.Error("Insert key2 не удался")
	}
	if !hash.Insert("key3", "value3") {
		t.Error("Insert key3 не удался")
	}

	if hash.Insert("key4", "value4") {
		t.Error("Insert должен завершиться неудачей когда таблица полна")
	}

	if !hash.Remove("key2") {
		t.Error("Remove key2 не удался")
	}

	if !hash.Insert("key4", "value4") {
		t.Error("Insert должен быть успешным после удаления")
	}
}

func TestHashTableFree_EdgeCases(t *testing.T) {
	hash := NewHashTableFree(5)

	if _, found := hash.Find("nonexistent"); found {
		t.Error("Find должен возвращать false для несуществующего ключа")
	}

	if hash.Remove("nonexistent") {
		t.Error("Remove должен возвращать false для несуществующего ключа")
	}

	if !hash.Insert("", "empty value") {
		t.Error("Insert с пустым ключом должен быть успешным")
	}
	if val, found := hash.Find(""); !found || val != "empty value" {
		t.Error("Find с пустым ключом не удался")
	}
	if !hash.Remove("") {
		t.Error("Remove с пустым ключом должен быть успешным")
	}
}

func TestHashTableFree_GetStats(t *testing.T) {
	hash := NewHashTableFree(10)

	tableSize, occupied := hash.GetStats()
	if tableSize != 10 {
		t.Errorf("Размер таблицы должен быть 10, получено %d", tableSize)
	}
	if occupied != 0 {
		t.Errorf("Занято должно быть 0, получено %d", occupied)
	}

	hash.Insert("key1", "value1")
	hash.Insert("key2", "value2")
	hash.Insert("key3", "value3")

	_, occupied = hash.GetStats()
	if occupied != 3 {
		t.Errorf("Занято должно быть 3, получено %d", occupied)
	}

	hash.Remove("key2")
	_, occupied = hash.GetStats()
	if occupied != 2 {
		t.Errorf("Занято должно быть 2 после удаления, получено %d", occupied)
	}
}

func TestHashTableFree_Copy(t *testing.T) {
	hash := NewHashTableFree(5)
	hash.Insert("key1", "value1")
	hash.Insert("key2", "value2")
	hash.Insert("key3", "value3")

	copyHash := hash.Copy()
	if copyHash.GetSize() != hash.GetSize() {
		t.Errorf("Несоответствие размера копии: оригинал=%d, копия=%d", hash.GetSize(), copyHash.GetSize())
	}

	hash.Insert("key1", "modified")

	if val, found := copyHash.Find("key1"); !found || val != "value1" {
		t.Error("Копия должна быть независимой от оригинала")
	}

	copyHash.Insert("key4", "value4")

	if _, found := hash.Find("key4"); found {
		t.Error("Оригинал не должен иметь key4")
	}
}

func TestHashTableFree_RandomOperations(t *testing.T) {
	rand.Seed(time.Now().UnixNano())
	hash := NewHashTableFree(100)
	operations := 1000

	for i := 0; i < operations; i++ {
		op := rand.Intn(4)
		key := randomKey()
		value := randomValue()

		switch op {
		case 0:
			hash.Insert(key, value)
		case 1:
			hash.Find(key)
		case 2:
			hash.Remove(key)
		case 3:
			hash.Insert(key, value)
		}
	}
}

func TestEdgeCases_Random(t *testing.T) {
	rand.Seed(time.Now().UnixNano())
	testCases := []struct {
		name  string
		value string
	}{
		{"empty", ""},
		{"whitespace", "   "},
		{"newline", "\n"},
		{"tab", "\t"},
		{"special", "!@#$%^&*()"},
		{"unicode", "🎉🍕🚀"},
		{"long", randomString(1000)},
		{"numeric", "1234567890"},
		{"mixed", "abc123!@#"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			arr := NewArray()
			arr.PushEnd(tc.value)
			if val, ok := arr.Get(0); !ok || val != tc.value {
				t.Errorf("Массив не удался для значения: %s", tc.name)
			}

			hashChain := NewHashTableChain(10)
			hashFree := NewHashTableFree(10)

			key := "key_" + tc.name
			hashChain.Insert(key, tc.value)
			hashFree.Insert(key, tc.value)

			if val, found := hashChain.Find(key); !found || val != tc.value {
				t.Errorf("HashChain не удался для значения: %s", tc.name)
			}
			if val, found := hashFree.Find(key); !found || val != tc.value {
				t.Errorf("HashFree не удался для значения: %s", tc.name)
			}
		})
	}
}

func TestIntegration_RandomDataFlow(t *testing.T) {
	rand.Seed(time.Now().UnixNano())
	const dataSize = 100

	keys := make([]string, dataSize)
	values := make([]string, dataSize)
	numbers := make([]int, dataSize)

	usedNumbers := make(map[int]bool)
	for i := 0; i < dataSize; i++ {
		keys[i] = randomKey()
		values[i] = randomValue()

		num := rand.Intn(10000)
		for usedNumbers[num] {
			num = rand.Intn(10000)
		}
		numbers[i] = num
		usedNumbers[num] = true
	}

	arr := NewArray()
	flist := NewFList()
	llist := NewLList()
	stack := NewStack()
	queue := NewQueue()
	tree := NewRBTree()
	hashChain := NewHashTableChain(50)
	hashFree := NewHashTableFree(100)

	for i := 0; i < dataSize; i++ {
		arr.PushEnd(values[i])

		if i == 0 {
			flist.Create(values[i])
			llist.Create(values[i])
			stack.Create(values[i])
			queue.Create(values[i])
		} else {
			flist.AddTail(values[i])
			llist.AddTail(values[i])
			stack.Push(values[i])
			queue.Push(values[i])
		}

		tree.Add(numbers[i])

		hashChain.Insert(keys[i], values[i])
		hashFree.Insert(keys[i], values[i])
	}

	if arr.GetSize() != dataSize {
		t.Errorf("Несоответствие размера массива: ожидалось %d, получено %d", dataSize, arr.GetSize())
	}
	if flist.Size() != dataSize {
		t.Errorf("Несоответствие размера FList: ожидалось %d, получено %d", dataSize, flist.Size())
	}
	if llist.Size() != dataSize {
		t.Errorf("Несоответствие размера LList: ожидалось %d, получено %d", dataSize, llist.Size())
	}
	if stack.Size() != dataSize {
		t.Errorf("Несоответствие размера стека: ожидалось %d, получено %d", dataSize, stack.Size())
	}
	if queue.Size() != dataSize {
		t.Errorf("Несоответствие размера очереди: ожидалось %d, получено %d", dataSize, queue.Size())
	}
	if tree.Size() != dataSize {
		t.Errorf("Несоответствие размера дерева: ожидалось %d, получено %d", dataSize, tree.Size())
	}

	if tree.GetRoot() != nil && tree.GetRoot().GetColor() != BLACK {
		t.Error("Корень дерева не черный")
	}

	for i := 0; i < 100; i++ {
		idx := rand.Intn(dataSize)

		if idx < arr.GetSize() {
			arr.Get(idx)
		}
		if idx < flist.Size() {
			flist.GetByIndex(idx)
		}
		if idx < llist.Size() {
			llist.GetByIndex(idx)
		}

		if idx < len(keys) {
			hashChain.Find(keys[idx])
			hashFree.Find(keys[idx])
		}
	}
}

func TestIntegration_AllStructures(t *testing.T) {
	rand.Seed(time.Now().UnixNano())
	arr := NewArray()
	flist := NewFList()
	llist := NewLList()
	stack := NewStack()
	queue := NewQueue()
	tree := NewRBTree()
	hashChain := NewHashTableChain(20)
	hashFree := NewHashTableFree(20)

	usedNumbers := make(map[int]bool)

	for i := 0; i < 10; i++ {
		val := "value" + strconv.Itoa(i)
		key := "key" + strconv.Itoa(i)

		num := i * 10
		for usedNumbers[num] {
			num = rand.Intn(1000)
		}
		usedNumbers[num] = true

		arr.PushEnd(val)

		if i == 0 {
			flist.Create(val)
			llist.Create(val)
			stack.Create(val)
			queue.Create(val)
		} else {
			flist.AddTail(val)
			llist.AddTail(val)
			stack.Push(val)
			queue.Push(val)
		}

		tree.Add(num)
		hashChain.Insert(key, val)
		hashFree.Insert(key, val)
	}

	if arr.GetSize() != 10 {
		t.Error("Некорректный размер массива")
	}
	if flist.Size() != 10 {
		t.Error("Некорректный размер FList")
	}
	if llist.Size() != 10 {
		t.Error("Некорректный размер LList")
	}
	if stack.Size() != 10 {
		t.Error("Некорректный размер стека")
	}
	if queue.Size() != 10 {
		t.Error("Некорректный размер очереди")
	}
	if tree.Size() != 10 {
		t.Error("Некорректный размер дерева")
	}

	for i := 0; i < 10; i++ {
		val := "value" + strconv.Itoa(i)
		key := "key" + strconv.Itoa(i)

		if arrVal, ok := arr.Get(i); !ok || arrVal != val {
			t.Errorf("Получение из массива не удалось для индекса %d", i)
		}

		if node, ok := flist.GetByIndex(i); !ok || node.GetData() != val {
			t.Errorf("Получение из FList не удалось для индекса %d", i)
		}

		if hashVal, ok := hashChain.Find(key); !ok || hashVal != val {
			t.Errorf("Получение из HashChain не удалось для ключа %s", key)
		}
		if hashVal, ok := hashFree.Find(key); !ok || hashVal != val {
			t.Errorf("Получение из HashFree не удалось для ключа %s", key)
		}
	}

	stackVal, _ := stack.Pop()
	if stackVal != "value9" {
		t.Error("Свойство LIFO стека нарушено")
	}

	queueVal, _ := queue.Pop()
	if queueVal != "value0" {
		t.Error("Свойство FIFO очереди нарушено")
	}

	if tree.GetRoot().GetColor() != BLACK {
		t.Error("Корень дерева должен быть черным")
	}

	inOrder := tree.InOrder()
	if len(inOrder) != 10 {
		t.Error("Некорректная длина обхода дерева в порядке возрастания")
	}

	for i := 1; i < len(inOrder); i++ {
		if inOrder[i] <= inOrder[i-1] {
			t.Error("Обход дерева в порядке возрастания не отсортирован")
		}
	}
}

func TestIntegration_CopyAllStructures(t *testing.T) {
	rand.Seed(time.Now().UnixNano())
	arr := NewArray()
	flist := NewFList()
	llist := NewLList()
	stack := NewStack()
	queue := NewQueue()
	tree := NewRBTree()
	hashChain := NewHashTableChain(10)
	hashFree := NewHashTableFree(10)

	usedNumbers := make(map[int]bool)

	for i := 0; i < 5; i++ {
		val := "val" + strconv.Itoa(i)
		key := "key" + strconv.Itoa(i)

		num := i
		for usedNumbers[num] {
			num = rand.Intn(100)
		}
		usedNumbers[num] = true

		arr.PushEnd(val)
		if i == 0 {
			flist.Create(val)
			llist.Create(val)
			stack.Create(val)
			queue.Create(val)
		} else {
			flist.AddTail(val)
			llist.AddTail(val)
			stack.Push(val)
			queue.Push(val)
		}
		tree.Add(num)
		hashChain.Insert(key, val)
		hashFree.Insert(key, val)
	}

	arrCopy := arr.Copy()
	flistCopy := flist.Copy()
	llistCopy := llist.Copy()
	stackCopy := stack.Copy()
	queueCopy := queue.Copy()
	hashChainCopy := hashChain.Copy()
	hashFreeCopy := hashFree.Copy()

	arr.Swap("modified", 0)
	flist.DeleteHead()
	llist.DeleteHead()
	stack.Pop()
	queue.Pop()
	tree.Remove(0)
	hashChain.Insert("key0", "modified")
	hashFree.Insert("key0", "modified")

	if val, ok := arrCopy.Get(0); !ok || val == "modified" {
		t.Error("Копия массива должна быть независимой")
	}
	if flistCopy.Size() == flist.Size() {
		t.Error("Копия FList должна быть независимой")
	}
	if llistCopy.Size() == llist.Size() {
		t.Error("Копия LList должна быть независимой")
	}
	if stackCopy.Size() == stack.Size() {
		t.Error("Копия стека должна быть независимой")
	}
	if queueCopy.Size() == queue.Size() {
		t.Error("Копия очереди должна быть независимой")
	}
	if val, ok := hashChainCopy.Find("key0"); !ok || val == "modified" {
		t.Error("Копия HashChain должна быть независимой")
	}
	if val, ok := hashFreeCopy.Find("key0"); !ok || val == "modified" {
		t.Error("Копия HashFree должна быть независимой")
	}
}

func TestComparative_InsertionSpeed(t *testing.T) {
	rand.Seed(time.Now().UnixNano())
	const size = 1000

	start := time.Now()
	arr := NewArray()
	for i := 0; i < size; i++ {
		arr.PushEnd(randomString(5))
	}
	arrayTime := time.Since(start)

	start = time.Now()
	flist := NewFList()
	flist.Create(randomString(5))
	for i := 1; i < size; i++ {
		flist.AddTail(randomString(5))
	}
	flistTime := time.Since(start)

	start = time.Now()
	llist := NewLList()
	llist.Create(randomString(5))
	for i := 1; i < size; i++ {
		llist.AddTail(randomString(5))
	}
	llistTime := time.Since(start)

	t.Logf("Время вставки для %d элементов:", size)
	t.Logf("  Массив:  %v", arrayTime)
	t.Logf("  FList:  %v", flistTime)
	t.Logf("  LList:  %v", llistTime)

	if llistTime > flistTime*2 {
		t.Log("Предупреждение: LList медленнее чем ожидалось по сравнению с FList")
	}
}

func TestMemorySafety_Array(t *testing.T) {
	rand.Seed(time.Now().UnixNano())
	arr := NewArray()

	for i := 0; i < 10000; i++ {
		arr.PushEnd(randomString(100))
	}

	for i := 0; i < 10000; i++ {
		arr.Remove(0)
	}

	if arr.GetSize() != 0 {
		t.Error("Массив должен быть пустым после удаления всех элементов")
	}

	for i := 0; i < 100; i++ {
		arr.PushEnd(randomString(10))
	}

	if arr.GetSize() != 100 {
		t.Error("Должна быть возможность добавлять элементы после очистки")
	}
}

func TestMemorySafety_HashTables(t *testing.T) {
	rand.Seed(time.Now().UnixNano())
	hashChain := NewHashTableChain(100)
	hashFree := NewHashTableFree(100)

	for i := 0; i < 1000; i++ {
		key := randomString(10)
		value := randomString(20)
		hashChain.Insert(key, value)
		hashFree.Insert(key, value)
	}

	removedCount := 0
	for i := 0; i < 500; i++ {
		key := randomString(10)
		if hashChain.Remove(key) {
			removedCount++
		}
		hashFree.Remove(key)
	}

	for i := 0; i < 100; i++ {
		key := randomString(10)
		value := randomString(20)
		hashChain.Insert(key, value)
		hashFree.Insert(key, value)
	}
}

func TestBoundaryConditions(t *testing.T) {
	rand.Seed(time.Now().UnixNano())
	t.Run("LargeArray", func(t *testing.T) {
		arr := NewArray()
		for i := 0; i < 100000; i++ {
			arr.PushEnd(strconv.Itoa(i))
		}
		if arr.GetSize() != 100000 {
			t.Error("Некорректный размер большого массива")
		}
	})

	t.Run("LargeTree", func(t *testing.T) {
		tree := NewRBTree()
		for i := 0; i < 10000; i++ {
			tree.Add(i)
		}
		if tree.Size() != 10000 {
			t.Error("Некорректный размер большого дерева")
		}
	})

	t.Run("EmptyStrings", func(t *testing.T) {
		arr := NewArray()
		arr.PushEnd("")
		arr.PushEnd("")
		arr.PushEnd("")

		if arr.GetSize() != 3 {
			t.Error("Некорректный размер массива с пустыми строками")
		}

		if val, ok := arr.Get(0); !ok || val != "" {
			t.Error("Пустая строка некорректно сохранена")
		}

		hashChain := NewHashTableChain(10)
		hashFree := NewHashTableFree(10)
		hashChain.Insert("", "empty")
		hashFree.Insert("", "empty")

		if val, found := hashChain.Find(""); !found || val != "empty" {
			t.Error("HashChain с пустым ключом не удался")
		}
		if val, found := hashFree.Find(""); !found || val != "empty" {
			t.Error("HashFree с пустым ключом не удался")
		}
	})

	t.Run("SpecialCharacters", func(t *testing.T) {
		arr := NewArray()
		special := "!@#$%^&*()_+-=[]{}|;':\",./<>?"
		arr.PushEnd(special)

		if val, ok := arr.Get(0); !ok || val != special {
			t.Error("Специальные символы некорректно сохранены")
		}

		hashChain := NewHashTableChain(10)
		hashFree := NewHashTableFree(10)
		hashChain.Insert(special, "special value")
		hashFree.Insert(special, "special value")

		if val, found := hashChain.Find(special); !found || val != "special value" {
			t.Error("HashChain со специальными символами не удался")
		}
		if val, found := hashFree.Find(special); !found || val != "special value" {
			t.Error("HashFree со специальными символами не удался")
		}
	})
}

func TestSerializationEquivalence(t *testing.T) {
	arr := NewArray()
	originalData := []string{"a", "b", "c", "d", "e"}
	arr.SetData(originalData)

	copiedData := arr.GetData()
	if len(copiedData) != len(originalData) {
		t.Error("Несоответствие длины GetData")
	}
	for i := range originalData {
		if copiedData[i] != originalData[i] {
			t.Error("Несоответствие элемента GetData")
		}
	}

	arrCopy := arr.Copy()
	if arrCopy.GetSize() != arr.GetSize() {
		t.Error("Несоответствие размера копии")
	}
	for i := 0; i < arr.GetSize(); i++ {
		orig, _ := arr.Get(i)
		copy, _ := arrCopy.Get(i)
		if orig != copy {
			t.Error("Несоответствие элемента копии")
		}
	}
}

func TestNodeSetters(t *testing.T) {
	flNode := NewFLNode("initial", nil)
	flNode.SetData("new data")
	flNode.SetNext(NewFLNode("next", nil))
	if flNode.GetData() != "new data" {
		t.Error("FLNode SetData не удался")
	}
	if flNode.GetNext() == nil {
		t.Error("FLNode SetNext не удался")
	}

	llNode := NewLLNode("initial", nil, nil)
	llNode.SetData("new data")
	llNode.SetPrevious(NewLLNode("prev", nil, nil))
	llNode.SetNext(NewLLNode("next", nil, nil))
	if llNode.GetData() != "new data" {
		t.Error("LLNode SetData не удался")
	}
	if llNode.GetPrevious() == nil {
		t.Error("LLNode SetPrevious не удался")
	}
	if llNode.GetNext() == nil {
		t.Error("LLNode SetNext не удался")
	}

	qNode := NewQNode("initial", nil, nil)
	qNode.SetData("new data")
	qNode.SetPrevious(NewQNode("prev", nil, nil))
	qNode.SetNext(NewQNode("next", nil, nil))
	if qNode.GetData() != "new data" {
		t.Error("QNode SetData не удался")
	}
	if qNode.GetPrevious() == nil {
		t.Error("QNode SetPrevious не удался")
	}
	if qNode.GetNext() == nil {
		t.Error("QNode SetNext не удался")
	}

	sNode := NewSNode("initial", nil)
	sNode.SetData("new data")
	sNode.SetNext(NewSNode("next", nil))
	if sNode.GetData() != "new data" {
		t.Error("SNode SetData не удался")
	}
	if sNode.GetNext() == nil {
		t.Error("SNode SetNext не удался")
	}

	rbNode := NewRBNode(10, RED, nil, nil, nil)
	rbNode.SetData(20)
	rbNode.SetColor(BLACK)
	rbNode.SetParent(NewRBNode(5, RED, nil, nil, nil))
	rbNode.SetLeft(NewRBNode(15, RED, nil, nil, nil))
	rbNode.SetRight(NewRBNode(25, RED, nil, nil, nil))
	if rbNode.GetData() != 20 {
		t.Error("RBNode SetData не удался")
	}
	if rbNode.GetColor() != BLACK {
		t.Error("RBNode SetColor не удался")
	}
	if rbNode.GetParent() == nil {
		t.Error("RBNode SetParent не удался")
	}
	if rbNode.GetLeft() == nil {
		t.Error("RBNode SetLeft не удался")
	}
	if rbNode.GetRight() == nil {
		t.Error("RBNode SetRight не удался")
	}

	chain := NewChain("key", "value")
	chain.SetKey("new key")
	chain.SetData("new value")
	chain.SetNext(NewChain("next key", "next value"))
	if chain.GetKey() != "new key" {
		t.Error("Chain SetKey не удался")
	}
	if chain.GetData() != "new value" {
		t.Error("Chain SetData не удался")
	}
	if chain.GetNext() == nil {
		t.Error("Chain SetNext не удался")
	}
}

func TestAllDataStructures_StressTest(t *testing.T) {
	rand.Seed(time.Now().UnixNano())

	t.Run("ArrayStress", func(t *testing.T) {
		arr := NewArray()
		for i := 0; i < 10000; i++ {
			arr.PushEnd(fmt.Sprintf("value%d", i))
		}
		for i := 0; i < 5000; i++ {
			arr.Remove(0)
		}
		for i := 0; i < 2500; i++ {
			arr.Push("inserted", i*2)
		}
		if arr.GetSize() != 7500 {
			t.Errorf("Размер массива должен быть 7500, получено %d", arr.GetSize())
		}
	})

	t.Run("RBTreeStress", func(t *testing.T) {
		tree := NewRBTree()
		for i := 0; i < 1000; i++ {
			tree.Add(rand.Intn(10000))
		}

		for i := 0; i < 500; i++ {
			val := rand.Intn(10000)
			tree.Remove(val)
		}

		if tree.GetRoot() != nil {
			checkBasicRBProperties(t, tree.GetRoot())
		}
	})

	t.Run("HashChainStress", func(t *testing.T) {
		hash := NewHashTableChain(100)
		for i := 0; i < 1000; i++ {
			key := fmt.Sprintf("key%d", i)
			value := fmt.Sprintf("value%d", i)
			hash.Insert(key, value)
		}

		for i := 0; i < 500; i++ {
			key := fmt.Sprintf("key%d", i)
			hash.Remove(key)
		}

		for i := 500; i < 1000; i++ {
			key := fmt.Sprintf("key%d", i)
			expected := fmt.Sprintf("value%d", i)
			if val, found := hash.Find(key); !found || val != expected {
				t.Errorf("Ключ %s не найден или неверное значение", key)
			}
		}
	})
}

func BenchmarkArray_PushEnd(b *testing.B) {
	arr := NewArray()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		arr.PushEnd(randomString(10))
	}
}

func BenchmarkArray_Get(b *testing.B) {
	arr := randomArray(10000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		arr.Get(rand.Intn(arr.GetSize()))
	}
}

func BenchmarkArray_Remove(b *testing.B) {
	arr := randomArray(10000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if arr.GetSize() > 0 {
			arr.Remove(rand.Intn(arr.GetSize()))
		}
	}
}

func BenchmarkFList_AddTail(b *testing.B) {
	flist := NewFList()
	flist.Create("start")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		flist.AddTail(randomString(10))
	}
}

func BenchmarkFList_GetByIndex(b *testing.B) {
	flist := randomFList(10000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		flist.GetByIndex(rand.Intn(flist.Size()))
	}
}

func BenchmarkFList_DeleteData(b *testing.B) {
	flist := randomFList(10000)
	toDelete := make([]string, b.N)
	for i := range toDelete {
		toDelete[i] = randomString(5)
		flist.AddTail(toDelete[i])
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		flist.DeleteData(toDelete[i])
	}
}

func BenchmarkLList_AddTail(b *testing.B) {
	llist := NewLList()
	llist.Create("start")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		llist.AddTail(randomString(10))
	}
}

func BenchmarkLList_GetByIndex(b *testing.B) {
	llist := randomLList(10000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		llist.GetByIndex(rand.Intn(llist.Size()))
	}
}

func BenchmarkLList_DeleteData(b *testing.B) {
	llist := randomLList(10000)
	toDelete := make([]string, b.N)
	for i := range toDelete {
		toDelete[i] = randomString(5)
		llist.AddTail(toDelete[i])
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		llist.DeleteData(toDelete[i])
	}
}

func BenchmarkStack_Push(b *testing.B) {
	stack := NewStack()
	stack.Create("start")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		stack.Push(randomString(10))
	}
}

func BenchmarkStack_Pop(b *testing.B) {
	stack := randomStack(10000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		stack.Pop()
	}
}

func BenchmarkQueue_Push(b *testing.B) {
	queue := NewQueue()
	queue.Create("start")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		queue.Push(randomString(10))
	}
}

func BenchmarkQueue_Pop(b *testing.B) {
	queue := randomQueue(10000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		queue.Pop()
	}
}

func BenchmarkRBTree_Add(b *testing.B) {
	tree := NewRBTree()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tree.Add(rand.Intn(1000000))
	}
}

func BenchmarkRBTree_Find(b *testing.B) {
	tree := randomRBTree(10000)
	toFind := make([]int, b.N)
	for i := range toFind {
		toFind[i] = rand.Intn(1000000)
		tree.Add(toFind[i])
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tree.Find(toFind[i])
	}
}

func BenchmarkRBTree_Remove(b *testing.B) {
	tree := randomRBTree(10000)
	toRemove := make([]int, b.N)
	for i := range toRemove {
		toRemove[i] = rand.Intn(1000000)
		tree.Add(toRemove[i])
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tree.Remove(toRemove[i])
	}
}

func BenchmarkHashTableChain_Insert(b *testing.B) {
	hash := NewHashTableChain(1000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hash.Insert(randomKey(), randomValue())
	}
}

func BenchmarkHashTableChain_Find(b *testing.B) {
	hash := randomHashTableChain(1000)
	keys := make([]string, b.N)
	for i := range keys {
		keys[i] = randomKey()
		hash.Insert(keys[i], randomValue())
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hash.Find(keys[i])
	}
}

func BenchmarkHashTableChain_Remove(b *testing.B) {
	hash := randomHashTableChain(1000)
	keys := make([]string, b.N)
	for i := range keys {
		keys[i] = randomKey()
		hash.Insert(keys[i], randomValue())
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hash.Remove(keys[i])
	}
}

func BenchmarkHashTableFree_Insert(b *testing.B) {
	hash := NewHashTableFree(1000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hash.Insert(randomKey(), randomValue())
	}
}

func BenchmarkHashTableFree_Find(b *testing.B) {
	hash := randomHashTableFree(1000)
	keys := make([]string, b.N)
	for i := range keys {
		keys[i] = randomKey()
		hash.Insert(keys[i], randomValue())
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hash.Find(keys[i])
	}
}

func BenchmarkHashTableFree_Remove(b *testing.B) {
	hash := randomHashTableFree(1000)
	keys := make([]string, b.N)
	for i := range keys {
		keys[i] = randomKey()
		hash.Insert(keys[i], randomValue())
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hash.Remove(keys[i])
	}
}

func BenchmarkAllDataStructures_Combined(b *testing.B) {
	b.Run("ArrayOperations", func(b *testing.B) {
		arr := randomArray(1000)
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			op := i % 4
			switch op {
			case 0:
				arr.PushEnd(randomString(5))
			case 1:
				if arr.GetSize() > 0 {
					arr.Get(rand.Intn(arr.GetSize()))
				}
			case 2:
				if arr.GetSize() > 0 {
					arr.Remove(rand.Intn(arr.GetSize()))
				}
			case 3:
				if arr.GetSize() > 0 {
					arr.Push(randomString(5), rand.Intn(arr.GetSize()))
				}
			}
		}
	})

	b.Run("ListOperations", func(b *testing.B) {
		llist := randomLList(1000)
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			op := i % 5
			switch op {
			case 0:
				llist.AddTail(randomString(5))
			case 1:
				llist.AddHead(randomString(5))
			case 2:
				if llist.Size() > 0 {
					llist.DeleteHead()
				}
			case 3:
				if llist.Size() > 0 {
					llist.DeleteTail()
				}
			case 4:
				if llist.Size() > 0 {
					llist.GetByIndex(rand.Intn(llist.Size()))
				}
			}
		}
	})

	b.Run("TreeOperations", func(b *testing.B) {
		tree := randomRBTree(1000)
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			op := i % 3
			val := rand.Intn(10000)
			switch op {
			case 0:
				tree.Add(val)
			case 1:
				tree.Find(val)
			case 2:
				tree.Remove(val)
			}
		}
	})

	b.Run("HashOperations", func(b *testing.B) {
		hash := randomHashTableChain(1000)
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			key := randomKey()
			value := randomValue()
			op := i % 3
			switch op {
			case 0:
				hash.Insert(key, value)
			case 1:
				hash.Find(key)
			case 2:
				hash.Remove(key)
			}
		}
	})
}
