package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type SerializationMode int

const (
	TEXT SerializationMode = iota
	BINARY
)

type Database struct {
	arrays     map[string]*Array
	flists     map[string]*FList
	llists     map[string]*LList
	queues     map[string]*Queue
	stacks     map[string]*Stack
	trees      map[string]*RBTree
	hashChains map[string]*HashTableChain
	hashFrees  map[string]*HashTableFree

	filename string
	mode     SerializationMode
}

func NewDatabase(file string, serializationMode SerializationMode) *Database {
	return &Database{
		arrays:     make(map[string]*Array),
		flists:     make(map[string]*FList),
		llists:     make(map[string]*LList),
		queues:     make(map[string]*Queue),
		stacks:     make(map[string]*Stack),
		trees:      make(map[string]*RBTree),
		hashChains: make(map[string]*HashTableChain),
		hashFrees:  make(map[string]*HashTableFree),
		filename:   file,
		mode:       serializationMode,
	}
}

func (db *Database) SaveToFile() {
	if db.mode == TEXT {
		db.saveToTextFile()
	} else {
		db.saveToBinaryFile()
	}
}

func (db *Database) LoadFromFile() {
	if db.mode == TEXT {
		db.loadFromTextFile()
	} else {
		db.loadFromBinaryFile()
	}
}

func (db *Database) saveToTextFile() {
	file, err := os.Create(db.filename)
	if err != nil {
		fmt.Printf("Ошибка, невозможно открыть файл %s\n", db.filename)
		return
	}
	defer func() {
		if err := file.Close(); err != nil {
			fmt.Printf("Ошибка закрытия файла: %v\n", err)
		}
	}()

	writer := bufio.NewWriter(file)

	// Сохраняем массивы
	if _, err := fmt.Fprintf(writer, "ARRAYS %d\n", len(db.arrays)); err != nil {
		fmt.Printf("Ошибка записи: %v\n", err)
		return
	}
	for name, array := range db.arrays {
		if _, err := fmt.Fprintf(writer, "ARRAY %s\n", name); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}

		size := array.GetSize()
		if _, err := fmt.Fprintf(writer, "%d\n", size); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}

		for i := 0; i < size; i++ {
			value, ok := array.Get(i)
			if !ok {
				continue
			}
			if _, err := fmt.Fprintf(writer, "%s\n", value); err != nil {
				fmt.Printf("Ошибка записи: %v\n", err)
				return
			}
		}
	}

	// Сохраняем односвязные списки
	if _, err := fmt.Fprintf(writer, "FLISTS %d\n", len(db.flists)); err != nil {
		fmt.Printf("Ошибка записи: %v\n", err)
		return
	}
	for name, flist := range db.flists {
		if _, err := fmt.Fprintf(writer, "FLIST %s\n", name); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}

		count := flist.Size()
		if _, err := fmt.Fprintf(writer, "%d\n", count); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}

		current := flist.GetHead()
		for current != nil {
			if _, err := fmt.Fprintf(writer, "%s\n", current.GetData()); err != nil {
				fmt.Printf("Ошибка записи: %v\n", err)
				return
			}
			current = current.GetNext()
		}
	}

	// Сохраняем двусвязные списки
	if _, err := fmt.Fprintf(writer, "LLISTS %d\n", len(db.llists)); err != nil {
		fmt.Printf("Ошибка записи: %v\n", err)
		return
	}
	for name, llist := range db.llists {
		if _, err := fmt.Fprintf(writer, "LLIST %s\n", name); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}

		count := llist.Size()
		if _, err := fmt.Fprintf(writer, "%d\n", count); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}

		current := llist.GetHead()
		for current != nil {
			if _, err := fmt.Fprintf(writer, "%s\n", current.GetData()); err != nil {
				fmt.Printf("Ошибка записи: %v\n", err)
				return
			}
			current = current.GetNext()
		}
	}

	// Сохраняем стеки
	if _, err := fmt.Fprintf(writer, "STACKS %d\n", len(db.stacks)); err != nil {
		fmt.Printf("Ошибка записи: %v\n", err)
		return
	}
	for name, stack := range db.stacks {
		if _, err := fmt.Fprintf(writer, "STACK %s\n", name); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}

		count := stack.Size()
		if _, err := fmt.Fprintf(writer, "%d\n", count); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}

		// Сохраняем элементы стека в обратном порядке
		var temp []string
		current := stack.GetHead()
		for current != nil {
			temp = append(temp, current.GetData())
			current = current.GetNext()
		}

		for i := len(temp) - 1; i >= 0; i-- {
			if _, err := fmt.Fprintf(writer, "%s\n", temp[i]); err != nil {
				fmt.Printf("Ошибка записи: %v\n", err)
				return
			}
		}
	}

	// Сохраняем очереди
	if _, err := fmt.Fprintf(writer, "QUEUES %d\n", len(db.queues)); err != nil {
		fmt.Printf("Ошибка записи: %v\n", err)
		return
	}
	for name, queue := range db.queues {
		if _, err := fmt.Fprintf(writer, "QUEUE %s\n", name); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}

		count := queue.Size()
		if _, err := fmt.Fprintf(writer, "%d\n", count); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}

		current := queue.GetHead()
		for current != nil {
			if _, err := fmt.Fprintf(writer, "%s\n", current.GetData()); err != nil {
				fmt.Printf("Ошибка записи: %v\n", err)
				return
			}
			current = current.GetNext()
		}
	}

	// Сохраняем деревья
	if _, err := fmt.Fprintf(writer, "TREES %d\n", len(db.trees)); err != nil {
		fmt.Printf("Ошибка записи: %v\n", err)
		return
	}
	for name, tree := range db.trees {
		if _, err := fmt.Fprintf(writer, "TREE %s\n", name); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}

		treeData := db.saveTreeToString(tree.GetRoot())
		if _, err := fmt.Fprintf(writer, "%d\n", len(treeData)); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}
		for _, data := range treeData {
			if _, err := fmt.Fprintf(writer, "%s\n", data); err != nil {
				fmt.Printf("Ошибка записи: %v\n", err)
				return
			}
		}
	}

	// Сохраняем хэш-таблицы с цепочками
	if _, err := fmt.Fprintf(writer, "HASHCHAINS %d\n", len(db.hashChains)); err != nil {
		fmt.Printf("Ошибка записи: %v\n", err)
		return
	}
	for name, hashTable := range db.hashChains {
		if _, err := fmt.Fprintf(writer, "HASHCHAIN %s\n", name); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}

		tableSize := hashTable.GetSize()
		if _, err := fmt.Fprintf(writer, "%d\n", tableSize); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}

		// Сохраняем все элементы хэш-таблицы
		var elements []struct {
			key   string
			value string
		}
		table := hashTable.GetTable()
		for i := 0; i < tableSize; i++ {
			current := table[i]
			for current != nil {
				elements = append(elements, struct {
					key   string
					value string
				}{current.GetKey(), current.GetData()})
				current = current.GetNext()
			}
		}

		if _, err := fmt.Fprintf(writer, "%d\n", len(elements)); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}
		for _, element := range elements {
			if _, err := fmt.Fprintf(writer, "%s\n", element.key); err != nil {
				fmt.Printf("Ошибка записи: %v\n", err)
				return
			}
			if _, err := fmt.Fprintf(writer, "%s\n", element.value); err != nil {
				fmt.Printf("Ошибка записи: %v\n", err)
				return
			}
		}
	}

	// Сохраняем хэш-таблицы со свободной адресацией
	if _, err := fmt.Fprintf(writer, "HASHFREES %d\n", len(db.hashFrees)); err != nil {
		fmt.Printf("Ошибка записи: %v\n", err)
		return
	}
	for name, hashTable := range db.hashFrees {
		if _, err := fmt.Fprintf(writer, "HASHFREE %s\n", name); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}

		tableSize := hashTable.GetSize()
		if _, err := fmt.Fprintf(writer, "%d\n", tableSize); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}

		// Сохраняем все непустые элементы
		var elements []struct {
			key   string
			value string
		}
		table := hashTable.GetTable()
		for i := 0; i < tableSize; i++ {
			if table[i].first != "_empty_" {
				elements = append(elements, struct {
					key   string
					value string
				}{table[i].first, table[i].second})
			}
		}

		if _, err := fmt.Fprintf(writer, "%d\n", len(elements)); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}
		for _, element := range elements {
			if _, err := fmt.Fprintf(writer, "%s\n", element.key); err != nil {
				fmt.Printf("Ошибка записи: %v\n", err)
				return
			}
			if _, err := fmt.Fprintf(writer, "%s\n", element.value); err != nil {
				fmt.Printf("Ошибка записи: %v\n", err)
				return
			}
		}
	}

	if err := writer.Flush(); err != nil {
		fmt.Printf("Ошибка сброса буфера: %v\n", err)
		return
	}

	fmt.Printf("База данных сохранена в текстовом формате: %s\n", db.filename)
}

func (db *Database) saveToBinaryFile() {
	file, err := os.Create(db.filename)
	if err != nil {
		fmt.Printf("Ошибка, невозможно открыть файл %s\n", db.filename)
		return
	}
	defer func() {
		if err := file.Close(); err != nil {
			fmt.Printf("Ошибка закрытия файла: %v\n", err)
		}
	}()

	// Сохраняем массивы
	arrayCount := uint64(len(db.arrays))
	if err := binary.Write(file, binary.LittleEndian, arrayCount); err != nil {
		fmt.Printf("Ошибка записи: %v\n", err)
		return
	}

	for name, array := range db.arrays {
		// Имя
		nameBytes := []byte(name)
		nameLength := uint64(len(nameBytes))
		if err := binary.Write(file, binary.LittleEndian, nameLength); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}
		if _, err := file.Write(nameBytes); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}

		// Размер массива
		arraySize := uint64(array.GetSize())
		if err := binary.Write(file, binary.LittleEndian, arraySize); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}

		// Элементы массива
		for i := 0; i < array.GetSize(); i++ {
			element, ok := array.Get(i)
			if !ok {
				continue
			}
			elementBytes := []byte(element)
			elementLength := uint64(len(elementBytes))
			if err := binary.Write(file, binary.LittleEndian, elementLength); err != nil {
				fmt.Printf("Ошибка записи: %v\n", err)
				return
			}
			if _, err := file.Write(elementBytes); err != nil {
				fmt.Printf("Ошибка записи: %v\n", err)
				return
			}
		}
	}

	// Сохраняем односвязные списки
	flistCount := uint64(len(db.flists))
	if err := binary.Write(file, binary.LittleEndian, flistCount); err != nil {
		fmt.Printf("Ошибка записи: %v\n", err)
		return
	}

	for name, flist := range db.flists {
		// Имя
		nameBytes := []byte(name)
		nameLength := uint64(len(nameBytes))
		if err := binary.Write(file, binary.LittleEndian, nameLength); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}
		if _, err := file.Write(nameBytes); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}

		// Количество элементов
		elementCount := uint64(flist.Size())
		if err := binary.Write(file, binary.LittleEndian, elementCount); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}

		// Элементы
		current := flist.GetHead()
		for current != nil {
			dataBytes := []byte(current.GetData())
			dataLength := uint64(len(dataBytes))
			if err := binary.Write(file, binary.LittleEndian, dataLength); err != nil {
				fmt.Printf("Ошибка записи: %v\n", err)
				return
			}
			if _, err := file.Write(dataBytes); err != nil {
				fmt.Printf("Ошибка записи: %v\n", err)
				return
			}
			current = current.GetNext()
		}
	}

	// Сохраняем двусвязные списки
	llistCount := uint64(len(db.llists))
	if err := binary.Write(file, binary.LittleEndian, llistCount); err != nil {
		fmt.Printf("Ошибка записи: %v\n", err)
		return
	}

	for name, llist := range db.llists {
		// Имя
		nameBytes := []byte(name)
		nameLength := uint64(len(nameBytes))
		if err := binary.Write(file, binary.LittleEndian, nameLength); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}
		if _, err := file.Write(nameBytes); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}

		// Количество элементов
		elementCount := uint64(llist.Size())
		if err := binary.Write(file, binary.LittleEndian, elementCount); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}

		// Элементы
		current := llist.GetHead()
		for current != nil {
			dataBytes := []byte(current.GetData())
			dataLength := uint64(len(dataBytes))
			if err := binary.Write(file, binary.LittleEndian, dataLength); err != nil {
				fmt.Printf("Ошибка записи: %v\n", err)
				return
			}
			if _, err := file.Write(dataBytes); err != nil {
				fmt.Printf("Ошибка записи: %v\n", err)
				return
			}
			current = current.GetNext()
		}
	}

	// Сохраняем стеки
	stackCount := uint64(len(db.stacks))
	if err := binary.Write(file, binary.LittleEndian, stackCount); err != nil {
		fmt.Printf("Ошибка записи: %v\n", err)
		return
	}

	for name, stack := range db.stacks {
		// Имя
		nameBytes := []byte(name)
		nameLength := uint64(len(nameBytes))
		if err := binary.Write(file, binary.LittleEndian, nameLength); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}
		if _, err := file.Write(nameBytes); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}

		// Количество элементов
		elementCount := uint64(stack.Size())
		if err := binary.Write(file, binary.LittleEndian, elementCount); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}

		// Элементы (сохраняем в обратном порядке для восстановления LIFO)
		var temp []string
		current := stack.GetHead()
		for current != nil {
			temp = append(temp, current.GetData())
			current = current.GetNext()
		}

		for i := len(temp) - 1; i >= 0; i-- {
			dataBytes := []byte(temp[i])
			dataLength := uint64(len(dataBytes))
			if err := binary.Write(file, binary.LittleEndian, dataLength); err != nil {
				fmt.Printf("Ошибка записи: %v\n", err)
				return
			}
			if _, err := file.Write(dataBytes); err != nil {
				fmt.Printf("Ошибка записи: %v\n", err)
				return
			}
		}
	}

	// Сохраняем очереди
	queueCount := uint64(len(db.queues))
	if err := binary.Write(file, binary.LittleEndian, queueCount); err != nil {
		fmt.Printf("Ошибка записи: %v\n", err)
		return
	}

	for name, queue := range db.queues {
		// Имя
		nameBytes := []byte(name)
		nameLength := uint64(len(nameBytes))
		if err := binary.Write(file, binary.LittleEndian, nameLength); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}
		if _, err := file.Write(nameBytes); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}

		// Количество элементов
		elementCount := uint64(queue.Size())
		if err := binary.Write(file, binary.LittleEndian, elementCount); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}

		// Элементы
		current := queue.GetHead()
		for current != nil {
			dataBytes := []byte(current.GetData())
			dataLength := uint64(len(dataBytes))
			if err := binary.Write(file, binary.LittleEndian, dataLength); err != nil {
				fmt.Printf("Ошибка записи: %v\n", err)
				return
			}
			if _, err := file.Write(dataBytes); err != nil {
				fmt.Printf("Ошибка записи: %v\n", err)
				return
			}
			current = current.GetNext()
		}
	}

	// Сохраняем деревья
	treeCount := uint64(len(db.trees))
	if err := binary.Write(file, binary.LittleEndian, treeCount); err != nil {
		fmt.Printf("Ошибка записи: %v\n", err)
		return
	}

	for name, tree := range db.trees {
		// Имя
		nameBytes := []byte(name)
		nameLength := uint64(len(nameBytes))
		if err := binary.Write(file, binary.LittleEndian, nameLength); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}
		if _, err := file.Write(nameBytes); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}

		// Сохраняем дерево в сериализованном виде
		treeData := db.saveTreeToString(tree.GetRoot())
		dataCount := uint64(len(treeData))
		if err := binary.Write(file, binary.LittleEndian, dataCount); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}

		for _, data := range treeData {
			dataBytes := []byte(data)
			dataLength := uint64(len(dataBytes))
			if err := binary.Write(file, binary.LittleEndian, dataLength); err != nil {
				fmt.Printf("Ошибка записи: %v\n", err)
				return
			}
			if _, err := file.Write(dataBytes); err != nil {
				fmt.Printf("Ошибка записи: %v\n", err)
				return
			}
		}
	}

	// Сохраняем хэш-таблицы с цепочками
	hashChainCount := uint64(len(db.hashChains))
	if err := binary.Write(file, binary.LittleEndian, hashChainCount); err != nil {
		fmt.Printf("Ошибка записи: %v\n", err)
		return
	}

	for name, hashTable := range db.hashChains {
		// Имя
		nameBytes := []byte(name)
		nameLength := uint64(len(nameBytes))
		if err := binary.Write(file, binary.LittleEndian, nameLength); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}
		if _, err := file.Write(nameBytes); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}

		// Размер таблицы
		tableSize := uint64(hashTable.GetSize())
		if err := binary.Write(file, binary.LittleEndian, tableSize); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}

		// Сохраняем все элементы
		var elements []struct {
			key   string
			value string
		}
		table := hashTable.GetTable()
		for i := 0; i < hashTable.GetSize(); i++ {
			current := table[i]
			for current != nil {
				elements = append(elements, struct {
					key   string
					value string
				}{current.GetKey(), current.GetData()})
				current = current.GetNext()
			}
		}

		elementCount := uint64(len(elements))
		if err := binary.Write(file, binary.LittleEndian, elementCount); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}

		for _, element := range elements {
			// Ключ
			keyBytes := []byte(element.key)
			keyLength := uint64(len(keyBytes))
			if err := binary.Write(file, binary.LittleEndian, keyLength); err != nil {
				fmt.Printf("Ошибка записи: %v\n", err)
				return
			}
			if _, err := file.Write(keyBytes); err != nil {
				fmt.Printf("Ошибка записи: %v\n", err)
				return
			}

			// Значение
			valueBytes := []byte(element.value)
			valueLength := uint64(len(valueBytes))
			if err := binary.Write(file, binary.LittleEndian, valueLength); err != nil {
				fmt.Printf("Ошибка записи: %v\n", err)
				return
			}
			if _, err := file.Write(valueBytes); err != nil {
				fmt.Printf("Ошибка записи: %v\n", err)
				return
			}
		}
	}

	// Сохраняем хэш-таблицы со свободной адресацией
	hashFreeCount := uint64(len(db.hashFrees))
	if err := binary.Write(file, binary.LittleEndian, hashFreeCount); err != nil {
		fmt.Printf("Ошибка записи: %v\n", err)
		return
	}

	for name, hashTable := range db.hashFrees {
		// Имя
		nameBytes := []byte(name)
		nameLength := uint64(len(nameBytes))
		if err := binary.Write(file, binary.LittleEndian, nameLength); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}
		if _, err := file.Write(nameBytes); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}

		// Размер таблицы
		tableSize := uint64(hashTable.GetSize())
		if err := binary.Write(file, binary.LittleEndian, tableSize); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}

		// Сохраняем все непустые элементы
		var elements []struct {
			key   string
			value string
		}
		table := hashTable.GetTable()
		for i := 0; i < hashTable.GetSize(); i++ {
			if table[i].first != "_empty_" {
				elements = append(elements, struct {
					key   string
					value string
				}{table[i].first, table[i].second})
			}
		}

		elementCount := uint64(len(elements))
		if err := binary.Write(file, binary.LittleEndian, elementCount); err != nil {
			fmt.Printf("Ошибка записи: %v\n", err)
			return
		}

		for _, element := range elements {
			// Ключ
			keyBytes := []byte(element.key)
			keyLength := uint64(len(keyBytes))
			if err := binary.Write(file, binary.LittleEndian, keyLength); err != nil {
				fmt.Printf("Ошибка записи: %v\n", err)
				return
			}
			if _, err := file.Write(keyBytes); err != nil {
				fmt.Printf("Ошибка записи: %v\n", err)
				return
			}

			// Значение
			valueBytes := []byte(element.value)
			valueLength := uint64(len(valueBytes))
			if err := binary.Write(file, binary.LittleEndian, valueLength); err != nil {
				fmt.Printf("Ошибка записи: %v\n", err)
				return
			}
			if _, err := file.Write(valueBytes); err != nil {
				fmt.Printf("Ошибка записи: %v\n", err)
				return
			}
		}
	}

	fmt.Printf("База данных сохранена в бинарном формате: %s\n", db.filename)
}

func (db *Database) loadFromTextFile() {
	file, err := os.Open(db.filename)
	if err != nil {
		fmt.Printf("Файл %s ненайден, создан новый файл\n", db.filename)
		return
	}
	defer func() {
		if err := file.Close(); err != nil {
			fmt.Printf("Ошибка закрытия файла: %v\n", err)
		}
	}()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		section := scanner.Text()
		if section == "" {
			continue
		}

		parts := strings.Fields(section)
		if len(parts) < 2 {
			continue
		}

		sectionName := parts[0]

		switch sectionName {
		case "ARRAYS":
			count, _ := strconv.Atoi(parts[1])
			for i := 0; i < count; i++ {
				if !scanner.Scan() {
					return
				}
				typeLine := scanner.Text()
				typeParts := strings.Fields(typeLine)
				if len(typeParts) < 3 {
					continue
				}
				name := typeParts[2]

				if !scanner.Scan() {
					return
				}
				sizeStr := scanner.Text()
				size, _ := strconv.Atoi(sizeStr)

				arr := NewArray()
				for j := 0; j < size; j++ {
					if !scanner.Scan() {
						return
					}
					value := scanner.Text()
					arr.PushEnd(value)
				}
				db.arrays[name] = arr
			}

		case "FLISTS":
			count, _ := strconv.Atoi(parts[1])
			for i := 0; i < count; i++ {
				if !scanner.Scan() {
					return
				}
				typeLine := scanner.Text()
				typeParts := strings.Fields(typeLine)
				if len(typeParts) < 3 {
					continue
				}
				name := typeParts[2]

				if !scanner.Scan() {
					return
				}
				elementCountStr := scanner.Text()
				elementCount, _ := strconv.Atoi(elementCountStr)

				flist := NewFList()
				if elementCount > 0 {
					var elements []string
					for j := 0; j < elementCount; j++ {
						if !scanner.Scan() {
							return
						}
						data := scanner.Text()
						elements = append(elements, data)
					}
					if len(elements) > 0 {
						flist.Create(elements[0])
						for j := 1; j < len(elements); j++ {
							flist.AddTail(elements[j])
						}
					}
				}
				db.flists[name] = flist
			}

		case "LLISTS":
			count, _ := strconv.Atoi(parts[1])
			for i := 0; i < count; i++ {
				if !scanner.Scan() {
					return
				}
				typeLine := scanner.Text()
				typeParts := strings.Fields(typeLine)
				if len(typeParts) < 3 {
					continue
				}
				name := typeParts[2]

				if !scanner.Scan() {
					return
				}
				elementCountStr := scanner.Text()
				elementCount, _ := strconv.Atoi(elementCountStr)

				llist := NewLList()
				if elementCount > 0 {
					if !scanner.Scan() {
						return
					}
					data := scanner.Text()
					llist.Create(data)

					for j := 1; j < elementCount; j++ {
						if !scanner.Scan() {
							return
						}
						data = scanner.Text()
						llist.AddTail(data)
					}
				}
				db.llists[name] = llist
			}

		case "STACKS":
			count, _ := strconv.Atoi(parts[1])
			for i := 0; i < count; i++ {
				if !scanner.Scan() {
					return
				}
				typeLine := scanner.Text()
				typeParts := strings.Fields(typeLine)
				if len(typeParts) < 3 {
					continue
				}
				name := typeParts[2]

				if !scanner.Scan() {
					return
				}
				elementCountStr := scanner.Text()
				elementCount, _ := strconv.Atoi(elementCountStr)

				stack := NewStack()
				if elementCount > 0 {
					var temp []string
					for j := 0; j < elementCount; j++ {
						if !scanner.Scan() {
							return
						}
						value := scanner.Text()
						temp = append(temp, value)
					}
					stack.Create(temp[elementCount-1])
					for j := elementCount - 2; j >= 0; j-- {
						stack.Push(temp[j])
					}
				}
				db.stacks[name] = stack
			}

		case "QUEUES":
			count, _ := strconv.Atoi(parts[1])
			for i := 0; i < count; i++ {
				if !scanner.Scan() {
					return
				}
				typeLine := scanner.Text()
				typeParts := strings.Fields(typeLine)
				if len(typeParts) < 3 {
					continue
				}
				name := typeParts[2]

				if !scanner.Scan() {
					return
				}
				elementCountStr := scanner.Text()
				elementCount, _ := strconv.Atoi(elementCountStr)

				queue := NewQueue()
				if elementCount > 0 {
					if !scanner.Scan() {
						return
					}
					data := scanner.Text()
					queue.Create(data)

					for j := 1; j < elementCount; j++ {
						if !scanner.Scan() {
							return
						}
						data = scanner.Text()
						queue.Push(data)
					}
				}
				db.queues[name] = queue
			}

		case "TREES":
			count, _ := strconv.Atoi(parts[1])
			for i := 0; i < count; i++ {
				if !scanner.Scan() {
					return
				}
				typeLine := scanner.Text()
				typeParts := strings.Fields(typeLine)
				if len(typeParts) < 3 {
					continue
				}
				name := typeParts[2]

				if !scanner.Scan() {
					return
				}
				elementCountStr := scanner.Text()
				elementCount, _ := strconv.Atoi(elementCountStr)

				tree := NewRBTree()
				if elementCount > 0 {
					var treeData []string
					for j := 0; j < elementCount; j++ {
						if !scanner.Scan() {
							return
						}
						data := scanner.Text()
						treeData = append(treeData, data)
					}
					index := 0
					tree.SetRoot(db.loadTreeFromString(treeData, 0, &index))
					// Восстанавливаем размер
					tree.size = len(treeData) / 5 // приблизительный расчет
				}
				db.trees[name] = tree
			}

		case "HASHCHAINS":
			count, _ := strconv.Atoi(parts[1])
			for i := 0; i < count; i++ {
				if !scanner.Scan() {
					return
				}
				typeLine := scanner.Text()
				typeParts := strings.Fields(typeLine)
				if len(typeParts) < 3 {
					continue
				}
				name := typeParts[2]

				if !scanner.Scan() {
					return
				}
				tableSizeStr := scanner.Text()
				tableSize, _ := strconv.Atoi(tableSizeStr)

				hashTable := NewHashTableChain(tableSize)

				if !scanner.Scan() {
					return
				}
				elementCountStr := scanner.Text()
				elementCount, _ := strconv.Atoi(elementCountStr)

				for j := 0; j < elementCount; j++ {
					if !scanner.Scan() {
						return
					}
					key := scanner.Text()
					if !scanner.Scan() {
						return
					}
					value := scanner.Text()
					hashTable.Insert(key, value)
				}
				db.hashChains[name] = hashTable
			}

		case "HASHFREES":
			count, _ := strconv.Atoi(parts[1])
			for i := 0; i < count; i++ {
				if !scanner.Scan() {
					return
				}
				typeLine := scanner.Text()
				typeParts := strings.Fields(typeLine)
				if len(typeParts) < 3 {
					continue
				}
				name := typeParts[2]

				if !scanner.Scan() {
					return
				}
				tableSizeStr := scanner.Text()
				tableSize, _ := strconv.Atoi(tableSizeStr)

				hashTable := NewHashTableFree(tableSize)

				if !scanner.Scan() {
					return
				}
				elementCountStr := scanner.Text()
				elementCount, _ := strconv.Atoi(elementCountStr)

				for j := 0; j < elementCount; j++ {
					if !scanner.Scan() {
						return
					}
					key := scanner.Text()
					if !scanner.Scan() {
						return
					}
					value := scanner.Text()
					hashTable.Insert(key, value)
				}
				db.hashFrees[name] = hashTable
			}
		}
	}

	fmt.Printf("База данных загружена из текстового файла: %s\n", db.filename)
}

func (db *Database) loadFromBinaryFile() {
	file, err := os.Open(db.filename)
	if err != nil {
		fmt.Printf("Файл %s ненайден, создан новый файл\n", db.filename)
		return
	}
	defer func() {
		if err := file.Close(); err != nil {
			fmt.Printf("Ошибка закрытия файла: %v\n", err)
		}
	}()

	// Загружаем массивы
	var arrayCount uint64
	if err := binary.Read(file, binary.LittleEndian, &arrayCount); err != nil {
		fmt.Printf("Ошибка чтения: %v\n", err)
		return
	}

	for i := uint64(0); i < arrayCount; i++ {
		var nameLength uint64
		if err := binary.Read(file, binary.LittleEndian, &nameLength); err != nil {
			fmt.Printf("Ошибка чтения: %v\n", err)
			return
		}
		nameBytes := make([]byte, nameLength)
		if _, err := file.Read(nameBytes); err != nil {
			fmt.Printf("Ошибка чтения: %v\n", err)
			return
		}
		name := string(nameBytes)

		var arraySize uint64
		if err := binary.Read(file, binary.LittleEndian, &arraySize); err != nil {
			fmt.Printf("Ошибка чтения: %v\n", err)
			return
		}

		arr := NewArray()
		for j := uint64(0); j < arraySize; j++ {
			var elementLength uint64
			if err := binary.Read(file, binary.LittleEndian, &elementLength); err != nil {
				fmt.Printf("Ошибка чтения: %v\n", err)
				return
			}
			elementBytes := make([]byte, elementLength)
			if _, err := file.Read(elementBytes); err != nil {
				fmt.Printf("Ошибка чтения: %v\n", err)
				return
			}
			element := string(elementBytes)
			arr.PushEnd(element)
		}
		db.arrays[name] = arr
	}

	// Загружаем односвязные списки
	var flistCount uint64
	if err := binary.Read(file, binary.LittleEndian, &flistCount); err != nil {
		fmt.Printf("Ошибка чтения: %v\n", err)
		return
	}

	for i := uint64(0); i < flistCount; i++ {
		var nameLength uint64
		if err := binary.Read(file, binary.LittleEndian, &nameLength); err != nil {
			fmt.Printf("Ошибка чтения: %v\n", err)
			return
		}
		nameBytes := make([]byte, nameLength)
		if _, err := file.Read(nameBytes); err != nil {
			fmt.Printf("Ошибка чтения: %v\n", err)
			return
		}
		name := string(nameBytes)

		var elementCount uint64
		if err := binary.Read(file, binary.LittleEndian, &elementCount); err != nil {
			fmt.Printf("Ошибка чтения: %v\n", err)
			return
		}

		flist := NewFList()
		if elementCount > 0 {
			var elements []string
			for j := uint64(0); j < elementCount; j++ {
				var dataLength uint64
				if err := binary.Read(file, binary.LittleEndian, &dataLength); err != nil {
					fmt.Printf("Ошибка чтения: %v\n", err)
					return
				}
				dataBytes := make([]byte, dataLength)
				if _, err := file.Read(dataBytes); err != nil {
					fmt.Printf("Ошибка чтения: %v\n", err)
					return
				}
				elements = append(elements, string(dataBytes))
			}
			if len(elements) > 0 {
				flist.Create(elements[0])
				for j := 1; j < len(elements); j++ {
					flist.AddTail(elements[j])
				}
			}
		}
		db.flists[name] = flist
	}

	// Загружаем двусвязные списки
	var llistCount uint64
	if err := binary.Read(file, binary.LittleEndian, &llistCount); err != nil {
		fmt.Printf("Ошибка чтения: %v\n", err)
		return
	}

	for i := uint64(0); i < llistCount; i++ {
		var nameLength uint64
		if err := binary.Read(file, binary.LittleEndian, &nameLength); err != nil {
			fmt.Printf("Ошибка чтения: %v\n", err)
			return
		}
		nameBytes := make([]byte, nameLength)
		if _, err := file.Read(nameBytes); err != nil {
			fmt.Printf("Ошибка чтения: %v\n", err)
			return
		}
		name := string(nameBytes)

		var elementCount uint64
		if err := binary.Read(file, binary.LittleEndian, &elementCount); err != nil {
			fmt.Printf("Ошибка чтения: %v\n", err)
			return
		}

		llist := NewLList()
		if elementCount > 0 {
			var elements []string
			for j := uint64(0); j < elementCount; j++ {
				var dataLength uint64
				if err := binary.Read(file, binary.LittleEndian, &dataLength); err != nil {
					fmt.Printf("Ошибка чтения: %v\n", err)
					return
				}
				dataBytes := make([]byte, dataLength)
				if _, err := file.Read(dataBytes); err != nil {
					fmt.Printf("Ошибка чтения: %v\n", err)
					return
				}
				elements = append(elements, string(dataBytes))
			}
			if len(elements) > 0 {
				llist.Create(elements[0])
				for j := 1; j < len(elements); j++ {
					llist.AddTail(elements[j])
				}
			}
		}
		db.llists[name] = llist
	}

	// Загружаем стеки
	var stackCount uint64
	if err := binary.Read(file, binary.LittleEndian, &stackCount); err != nil {
		fmt.Printf("Ошибка чтения: %v\n", err)
		return
	}

	for i := uint64(0); i < stackCount; i++ {
		var nameLength uint64
		if err := binary.Read(file, binary.LittleEndian, &nameLength); err != nil {
			fmt.Printf("Ошибка чтения: %v\n", err)
			return
		}
		nameBytes := make([]byte, nameLength)
		if _, err := file.Read(nameBytes); err != nil {
			fmt.Printf("Ошибка чтения: %v\n", err)
			return
		}
		name := string(nameBytes)

		var elementCount uint64
		if err := binary.Read(file, binary.LittleEndian, &elementCount); err != nil {
			fmt.Printf("Ошибка чтения: %v\n", err)
			return
		}

		stack := NewStack()
		if elementCount > 0 {
			var elements []string
			for j := uint64(0); j < elementCount; j++ {
				var dataLength uint64
				if err := binary.Read(file, binary.LittleEndian, &dataLength); err != nil {
					fmt.Printf("Ошибка чтения: %v\n", err)
					return
				}
				dataBytes := make([]byte, dataLength)
				if _, err := file.Read(dataBytes); err != nil {
					fmt.Printf("Ошибка чтения: %v\n", err)
					return
				}
				elements = append(elements, string(dataBytes))
			}
			// Восстанавливаем в обратном порядке для LIFO
			if len(elements) > 0 {
				stack.Create(elements[len(elements)-1])
				for j := len(elements) - 2; j >= 0; j-- {
					stack.Push(elements[j])
				}
			}
		}
		db.stacks[name] = stack
	}

	// Загружаем очереди
	var queueCount uint64
	if err := binary.Read(file, binary.LittleEndian, &queueCount); err != nil {
		fmt.Printf("Ошибка чтения: %v\n", err)
		return
	}

	for i := uint64(0); i < queueCount; i++ {
		var nameLength uint64
		if err := binary.Read(file, binary.LittleEndian, &nameLength); err != nil {
			fmt.Printf("Ошибка чтения: %v\n", err)
			return
		}
		nameBytes := make([]byte, nameLength)
		if _, err := file.Read(nameBytes); err != nil {
			fmt.Printf("Ошибка чтения: %v\n", err)
			return
		}
		name := string(nameBytes)

		var elementCount uint64
		if err := binary.Read(file, binary.LittleEndian, &elementCount); err != nil {
			fmt.Printf("Ошибка чтения: %v\n", err)
			return
		}

		queue := NewQueue()
		if elementCount > 0 {
			var elements []string
			for j := uint64(0); j < elementCount; j++ {
				var dataLength uint64
				if err := binary.Read(file, binary.LittleEndian, &dataLength); err != nil {
					fmt.Printf("Ошибка чтения: %v\n", err)
					return
				}
				dataBytes := make([]byte, dataLength)
				if _, err := file.Read(dataBytes); err != nil {
					fmt.Printf("Ошибка чтения: %v\n", err)
					return
				}
				elements = append(elements, string(dataBytes))
			}
			if len(elements) > 0 {
				queue.Create(elements[0])
				for j := 1; j < len(elements); j++ {
					queue.Push(elements[j])
				}
			}
		}
		db.queues[name] = queue
	}

	// Загружаем деревья
	var treeCount uint64
	if err := binary.Read(file, binary.LittleEndian, &treeCount); err != nil {
		fmt.Printf("Ошибка чтения: %v\n", err)
		return
	}

	for i := uint64(0); i < treeCount; i++ {
		var nameLength uint64
		if err := binary.Read(file, binary.LittleEndian, &nameLength); err != nil {
			fmt.Printf("Ошибка чтения: %v\n", err)
			return
		}
		nameBytes := make([]byte, nameLength)
		if _, err := file.Read(nameBytes); err != nil {
			fmt.Printf("Ошибка чтения: %v\n", err)
			return
		}
		name := string(nameBytes)

		var dataCount uint64
		if err := binary.Read(file, binary.LittleEndian, &dataCount); err != nil {
			fmt.Printf("Ошибка чтения: %v\n", err)
			return
		}

		var treeData []string
		for j := uint64(0); j < dataCount; j++ {
			var dataLength uint64
			if err := binary.Read(file, binary.LittleEndian, &dataLength); err != nil {
				fmt.Printf("Ошибка чтения: %v\n", err)
				return
			}
			dataBytes := make([]byte, dataLength)
			if _, err := file.Read(dataBytes); err != nil {
				fmt.Printf("Ошибка чтения: %v\n", err)
				return
			}
			treeData = append(treeData, string(dataBytes))
		}

		tree := NewRBTree()
		if len(treeData) > 0 {
			index := 0
			tree.SetRoot(db.loadTreeFromString(treeData, 0, &index))
			// Восстанавливаем размер
			tree.size = len(treeData) / 5 // приблизительный расчет
		}
		db.trees[name] = tree
	}

	// Загружаем хэш-таблицы с цепочками
	var hashChainCount uint64
	if err := binary.Read(file, binary.LittleEndian, &hashChainCount); err != nil {
		fmt.Printf("Ошибка чтения: %v\n", err)
		return
	}

	for i := uint64(0); i < hashChainCount; i++ {
		var nameLength uint64
		if err := binary.Read(file, binary.LittleEndian, &nameLength); err != nil {
			fmt.Printf("Ошибка чтения: %v\n", err)
			return
		}
		nameBytes := make([]byte, nameLength)
		if _, err := file.Read(nameBytes); err != nil {
			fmt.Printf("Ошибка чтения: %v\n", err)
			return
		}
		name := string(nameBytes)

		var tableSize uint64
		if err := binary.Read(file, binary.LittleEndian, &tableSize); err != nil {
			fmt.Printf("Ошибка чтения: %v\n", err)
			return
		}

		hashTable := NewHashTableChain(int(tableSize))

		var elementCount uint64
		if err := binary.Read(file, binary.LittleEndian, &elementCount); err != nil {
			fmt.Printf("Ошибка чтения: %v\n", err)
			return
		}

		for j := uint64(0); j < elementCount; j++ {
			var keyLength uint64
			if err := binary.Read(file, binary.LittleEndian, &keyLength); err != nil {
				fmt.Printf("Ошибка чтения: %v\n", err)
				return
			}
			keyBytes := make([]byte, keyLength)
			if _, err := file.Read(keyBytes); err != nil {
				fmt.Printf("Ошибка чтения: %v\n", err)
				return
			}
			key := string(keyBytes)

			var valueLength uint64
			if err := binary.Read(file, binary.LittleEndian, &valueLength); err != nil {
				fmt.Printf("Ошибка чтения: %v\n", err)
				return
			}
			valueBytes := make([]byte, valueLength)
			if _, err := file.Read(valueBytes); err != nil {
				fmt.Printf("Ошибка чтения: %v\n", err)
				return
			}
			value := string(valueBytes)

			hashTable.Insert(key, value)
		}
		db.hashChains[name] = hashTable
	}

	// Загружаем хэш-таблицы со свободной адресацией
	var hashFreeCount uint64
	if err := binary.Read(file, binary.LittleEndian, &hashFreeCount); err != nil {
		fmt.Printf("Ошибка чтения: %v\n", err)
		return
	}

	for i := uint64(0); i < hashFreeCount; i++ {
		var nameLength uint64
		if err := binary.Read(file, binary.LittleEndian, &nameLength); err != nil {
			fmt.Printf("Ошибка чтения: %v\n", err)
			return
		}
		nameBytes := make([]byte, nameLength)
		if _, err := file.Read(nameBytes); err != nil {
			fmt.Printf("Ошибка чтения: %v\n", err)
			return
		}
		name := string(nameBytes)

		var tableSize uint64
		if err := binary.Read(file, binary.LittleEndian, &tableSize); err != nil {
			fmt.Printf("Ошибка чтения: %v\n", err)
			return
		}

		hashTable := NewHashTableFree(int(tableSize))

		var elementCount uint64
		if err := binary.Read(file, binary.LittleEndian, &elementCount); err != nil {
			fmt.Printf("Ошибка чтения: %v\n", err)
			return
		}

		for j := uint64(0); j < elementCount; j++ {
			var keyLength uint64
			if err := binary.Read(file, binary.LittleEndian, &keyLength); err != nil {
				fmt.Printf("Ошибка чтения: %v\n", err)
				return
			}
			keyBytes := make([]byte, keyLength)
			if _, err := file.Read(keyBytes); err != nil {
				fmt.Printf("Ошибка чтения: %v\n", err)
				return
			}
			key := string(keyBytes)

			var valueLength uint64
			if err := binary.Read(file, binary.LittleEndian, &valueLength); err != nil {
				fmt.Printf("Ошибка чтения: %v\n", err)
				return
			}
			valueBytes := make([]byte, valueLength)
			if _, err := file.Read(valueBytes); err != nil {
				fmt.Printf("Ошибка чтения: %v\n", err)
				return
			}
			value := string(valueBytes)

			hashTable.Insert(key, value)
		}
		db.hashFrees[name] = hashTable
	}

	fmt.Printf("База данных загружена из бинарного файла: %s\n", db.filename)
}

func (db *Database) saveTreeToString(node *RBNode) []string {
	if node == nil {
		return []string{"NULL"}
	}

	var result []string
	result = append(result, strconv.Itoa(node.data))

	if node.color == RED {
		result = append(result, "RED")
	} else {
		result = append(result, "BLACK")
	}

	leftResult := db.saveTreeToString(node.left)
	rightResult := db.saveTreeToString(node.right)

	result = append(result, leftResult...)
	result = append(result, rightResult...)

	return result
}

func (db *Database) loadTreeFromString(data []string, index int, newIndex *int) *RBNode {
	if index >= len(data) || data[index] == "NULL" {
		*newIndex = index + 1
		return nil
	}

	nodeData, _ := strconv.Atoi(data[index])
	colorStr := data[index+1]

	var color Color
	if colorStr == "RED" {
		color = RED
	} else {
		color = BLACK
	}

	node := NewRBNode(nodeData, color, nil, nil, nil)

	node.left = db.loadTreeFromString(data, index+2, newIndex)
	if node.left != nil {
		node.left.parent = node
	}

	node.right = db.loadTreeFromString(data, *newIndex, newIndex)
	if node.right != nil {
		node.right.parent = node
	}

	return node
}

func (db *Database) ExecuteQuery(query string) string {
	tokens := strings.Fields(query)
	if len(tokens) == 0 {
		return "Ошибка, запрос пуст"
	}

	command := strings.ToUpper(tokens[0])

	// ==================== МАССИВЫ ====================
	if command == "MCREATE" && len(tokens) == 2 {
		name := tokens[1]
		db.arrays[name] = NewArray()
		return "Массив создан: " + name

	} else if command == "MSIZE" && len(tokens) == 2 {
		name := tokens[1]
		if array, exists := db.arrays[name]; exists {
			size := array.GetSize()
			return "Размер массива: " + strconv.Itoa(size)
		}
		return "Массив не найден"

	} else if command == "MPUSHEND" && len(tokens) == 3 {
		name := tokens[1]
		value := tokens[2]

		if _, exists := db.arrays[name]; !exists {
			db.arrays[name] = NewArray()
		}
		db.arrays[name].PushEnd(value)
		return "Добавлено в массив " + name + ": " + value

	} else if command == "MPUSH" && len(tokens) == 4 {
		name := tokens[1]
		index, err := strconv.Atoi(tokens[2])
		if err != nil {
			return "Некорректный индекс"
		}
		value := tokens[3]

		if _, exists := db.arrays[name]; !exists {
			db.arrays[name] = NewArray()
		}
		success := db.arrays[name].Push(value, index)
		if success {
			return "Добавлено в массив " + name + " по индексу " + tokens[2] + ": " + value
		}
		return "Ошибка при добавлении в массив"

	} else if command == "MDEL" && len(tokens) == 3 {
		name := tokens[1]
		index, err := strconv.Atoi(tokens[2])
		if err != nil {
			return "Некорректный индекс"
		}

		if array, exists := db.arrays[name]; exists {
			success := array.Remove(index)
			if success {
				return "Удален элемент из массива " + name + " по индексу " + tokens[2]
			}
			return "Ошибка при удалении элемента"
		}
		return "Массив не найден"

	} else if command == "MGET" && len(tokens) == 3 {
		name := tokens[1]
		index, err := strconv.Atoi(tokens[2])
		if err != nil {
			return "Некорректный индекс"
		}

		if array, exists := db.arrays[name]; exists {
			value, success := array.Get(index)
			if success {
				return "Элемент массива " + name + "[" + tokens[2] + "] = " + value
			}
			return "Ошибка при получении элемента"
		}
		return "Массив не найден"

	} else if command == "MPRINT" && len(tokens) == 2 {
		name := tokens[1]
		if array, exists := db.arrays[name]; exists {
			data := array.GetData()
			if len(data) == 0 {
				return "Массив " + name + " пуст"
			}
			result := "Массив " + name + ":\n"
			for i, item := range data {
				result += fmt.Sprintf("[%d]: %s\n", i, item)
			}
			return result
		}
		return "Массив не найден"

		// ==================== ХЭШ-ТАБЛИЦЫ С ЦЕПОЧКАМИ ====================
	} else if command == "CHAINHASH_CREATE" && len(tokens) == 3 {
		name := tokens[1]
		size, err := strconv.Atoi(tokens[2])
		if err != nil {
			return "Некорректный размер"
		}

		db.hashChains[name] = NewHashTableChain(size)
		return "Хэш-таблица с цепочками создана: " + name + " размером " + tokens[2]

	} else if command == "CHAINHASH_INSERT" && len(tokens) == 4 {
		name := tokens[1]
		key := tokens[2]
		value := tokens[3]

		if hashTable, exists := db.hashChains[name]; exists {
			success := hashTable.Insert(key, value)
			if success {
				return "Добавлено в хэш-таблицу " + name + ": ключ='" + key + "', значение='" + value + "'"
			}
			return "Ошибка при добавлении в хэш-таблицу"
		}
		return "Хэш-таблица с цепочками не найдена: " + name

	} else if command == "CHAINHASH_REMOVE" && len(tokens) == 3 {
		name := tokens[1]
		key := tokens[2]

		if hashTable, exists := db.hashChains[name]; exists {
			success := hashTable.Remove(key)
			if success {
				return "Удалено из хэш-таблицы " + name + ": ключ='" + key + "'"
			}
			return "Ключ не найден в хэш-таблице"
		}
		return "Хэш-таблица с цепочками не найдена: " + name

	} else if command == "CHAINHASH_FIND" && len(tokens) == 3 {
		name := tokens[1]
		key := tokens[2]

		if hashTable, exists := db.hashChains[name]; exists {
			value, found := hashTable.Find(key)
			if found {
				return "Найден в хэш-таблице " + name + ": ключ='" + key + "', значение='" + value + "'"
			}
			return "Ключ не найден в хэш-таблице"
		}
		return "Хэш-таблица с цепочками не найдена: " + name

	} else if command == "CHAINHASH_PRINT" && len(tokens) == 2 {
		name := tokens[1]

		if hashTable, exists := db.hashChains[name]; exists {
			tableSize, totalElements, _ := hashTable.GetStats()
			result := fmt.Sprintf("Хэш-таблица %s:\n", name)
			result += fmt.Sprintf("Размер таблицы: %d\n", tableSize)
			result += fmt.Sprintf("Всего элементов: %d\n", totalElements)
			result += "Цепочки:\n"

			table := hashTable.GetTable()
			for i := 0; i < tableSize; i++ {
				result += fmt.Sprintf("[%d]: ", i)
				current := table[i]
				if current == nil {
					result += "пусто\n"
				} else {
					for current != nil {
						result += fmt.Sprintf("(%s, %s)", current.GetKey(), current.GetData())
						if current.GetNext() != nil {
							result += " -> "
						}
						current = current.GetNext()
					}
					result += "\n"
				}
			}
			return result
		}
		return "Хэш-таблица с цепочками не найдена: " + name

		// ==================== ХЭШ-ТАБЛИЦЫ СО СВОБОДНОЙ АДРЕСАЦИЕЙ ====================
	} else if command == "FREEHASH_CREATE" && len(tokens) == 3 {
		name := tokens[1]
		size, err := strconv.Atoi(tokens[2])
		if err != nil {
			return "Некорректный размер"
		}

		db.hashFrees[name] = NewHashTableFree(size)
		return "Хэш-таблица со свободной адресацией создана: " + name + " размером " + tokens[2]

	} else if command == "FREEHASH_INSERT" && len(tokens) == 4 {
		name := tokens[1]
		key := tokens[2]
		value := tokens[3]

		if hashTable, exists := db.hashFrees[name]; exists {
			success := hashTable.Insert(key, value)
			if success {
				return "Добавлено в хэш-таблицу " + name + ": ключ='" + key + "', значение='" + value + "'"
			}
			return "Не удалось добавить элемент (нет свободного места)"
		}
		return "Хэш-таблица со свободной адресацией не найдена: " + name

	} else if command == "FREEHASH_REMOVE" && len(tokens) == 3 {
		name := tokens[1]
		key := tokens[2]

		if hashTable, exists := db.hashFrees[name]; exists {
			success := hashTable.Remove(key)
			if success {
				return "Удалено из хэш-таблицы " + name + ": ключ='" + key + "'"
			}
			return "Ключ не найден в хэш-таблице"
		}
		return "Хэш-таблица со свободной адресацией не найдена: " + name

	} else if command == "FREEHASH_FIND" && len(tokens) == 3 {
		name := tokens[1]
		key := tokens[2]

		if hashTable, exists := db.hashFrees[name]; exists {
			value, found := hashTable.Find(key)
			if found {
				return "Найден в хэш-таблице " + name + ": ключ='" + key + "', значение='" + value + "'"
			}
			return "Ключ не найден в хэш-таблице"
		}
		return "Хэш-таблица со свободной адресацией не найдена: " + name

	} else if command == "FREEHASH_PRINT" && len(tokens) == 2 {
		name := tokens[1]

		if hashTable, exists := db.hashFrees[name]; exists {
			tableSize, occupied := hashTable.GetStats()
			result := fmt.Sprintf("Хэш-таблица %s:\n", name)
			result += fmt.Sprintf("Размер таблицы: %d\n", tableSize)
			result += fmt.Sprintf("Занято ячеек: %d\n", occupied)
			result += fmt.Sprintf("Коэффициент заполнения: %.2f\n", float64(occupied)/float64(tableSize))
			result += "Содержимое:\n"

			table := hashTable.GetTable()
			for i := 0; i < tableSize; i++ {
				result += fmt.Sprintf("[%d]: ", i)
				if table[i].first == "_empty_" {
					result += "пусто\n"
				} else {
					result += fmt.Sprintf("(%s, %s)\n", table[i].first, table[i].second)
				}
			}
			return result
		}
		return "Хэш-таблица со свободной адресацией не найдена: " + name

	} else if command == "FPRINT" && len(tokens) == 2 {
		name := tokens[1]
		if flist, exists := db.flists[name]; exists {
			result := "Односвязный список " + name + ":\n"
			current := flist.GetHead()
			index := 0
			for current != nil {
				result += fmt.Sprintf("[%d]: %s\n", index, current.GetData())
				current = current.GetNext()
				index++
			}
			if index == 0 {
				result = "Список " + name + " пуст"
			}
			return result
		}
		return "Список не найден"

	} else if command == "LPRINT" && len(tokens) == 2 {
		name := tokens[1]
		if llist, exists := db.llists[name]; exists {
			result := "Двусвязный список " + name + ":\n"
			current := llist.GetHead()
			index := 0
			for current != nil {
				prevData := "nil"
				if current.GetPrevious() != nil {
					prevData = current.GetPrevious().GetData()
				}
				nextData := "nil"
				if current.GetNext() != nil {
					nextData = current.GetNext().GetData()
				}
				result += fmt.Sprintf("[%d]: %s (prev: %s, next: %s)\n", index, current.GetData(), prevData, nextData)
				current = current.GetNext()
				index++
			}
			if index == 0 {
				result = "Список " + name + " пуст"
			}
			return result
		}
		return "Список не найден"

	} else if command == "TPRINT" && len(tokens) == 2 {
		name := tokens[1]
		if tree, exists := db.trees[name]; exists {
			result := "Красно-черное дерево " + name + ":\n"
			result += fmt.Sprintf("Размер: %d\n", tree.Size())
			result += fmt.Sprintf("Высота: %d\n", tree.GetHeight())

			inOrder := tree.InOrder()
			if len(inOrder) > 0 {
				result += "In-order обход: "
				for i, val := range inOrder {
					if i > 0 {
						result += ", "
					}
					result += strconv.Itoa(val)
				}
				result += "\n"
			} else {
				result += "Дерево пустое\n"
			}
			return result
		}
		return "Дерево не найдено"

	} else if command == "QPRINT" && len(tokens) == 2 {
		name := tokens[1]
		if queue, exists := db.queues[name]; exists {
			result := "Очередь " + name + ":\n"
			result += fmt.Sprintf("Размер: %d\n", queue.Size())

			if queue.IsEmpty() {
				result += "Очередь пуста\n"
			} else {
				result += "Содержимое (от головы к хвосту):\n"
				current := queue.GetHead()
				index := 0
				for current != nil {
					result += fmt.Sprintf("[%d]: %s\n", index, current.GetData())
					current = current.GetNext()
					index++
				}
			}
			return result
		}
		return "Очередь не найдена"

	} else if command == "SPRINT" && len(tokens) == 2 {
		name := tokens[1]
		if stack, exists := db.stacks[name]; exists {
			result := "Стек " + name + ":\n"
			result += fmt.Sprintf("Размер: %d\n", stack.Size())

			if stack.IsEmpty() {
				result += "Стек пуст\n"
			} else {
				result += "Содержимое (сверху вниз):\n"
				current := stack.GetHead()
				index := 0
				for current != nil {
					result += fmt.Sprintf("[%d]: %s\n", index, current.GetData())
					current = current.GetNext()
					index++
				}
			}
			return result
		}
		return "Стек не найден"

	} else {
		return "Ошибка, неизвестная команда или неправильные аргументы"
	}
}

func printUsage() {
	fmt.Println("Использование: ./lab3 --file <имя_файла> --mode <text|binary> [--query '<команда>']")
	fmt.Println()

	fmt.Println("МАССИВЫ:")
	fmt.Println("  MCREATE <имя>                          - Создать массив")
	fmt.Println("  MSIZE <имя>                            - Получить размер массива")
	fmt.Println("  MPUSHEND <имя> <значение>              - Добавить в конец массива")
	fmt.Println("  MPUSH <имя> <индекс> <значение>        - Добавить по индексу")
	fmt.Println("  MDEL <имя> <индекс>                    - Удалить по индексу")
	fmt.Println("  MSWAP <имя> <значение> <индекс>        - Заменить элемент по индексу")
	fmt.Println("  MGET <имя> <индекс>                    - Получить элемент по индексу")
	fmt.Println("  MPRINT <имя>                           - Вывести массив")
	fmt.Println()

	fmt.Println("ОДНОСВЯЗНЫЕ СПИСКИ:")
	fmt.Println("  FCREATE <имя> <значение>               - Создать список")
	fmt.Println("  FGETINDEX <имя> <индекс>               - Получить значение по индексу")
	fmt.Println("  FGETDATA <имя> <значение>              - Найти узел по значению")
	fmt.Println("  FADDTAIL <имя> <значение>              - Добавить в конец")
	fmt.Println("  FADDHEAD <имя> <значение>              - Добавить в начало")
	fmt.Println("  FADDAFTERINDEX <имя> <индекс> <знач>   - Добавить после индекса")
	fmt.Println("  FADDBEFOREINDEX <имя> <индекс> <знач>  - Добавить до индекса")
	fmt.Println("  FDELTAIL <имя>                         - Удалить хвост")
	fmt.Println("  FDELHEAD <имя>                         - Удалить голову")
	fmt.Println("  FPRINT <имя>                           - Вывести список")
	fmt.Println()

	fmt.Println("ДВУСВЯЗНЫЕ СПИСКИ:")
	fmt.Println("  LCREATE <имя> <значение>               - Создать список")
	fmt.Println("  LGETINDEX <имя> <индекс>               - Получить значение по индексу")
	fmt.Println("  LADDTAIL <имя> <значение>              - Добавить в конец")
	fmt.Println("  LADDHEAD <имя> <значение>              - Добавить в начало")
	fmt.Println("  LDELTAIL <имя>                         - Удалить хвост")
	fmt.Println("  LDELHEAD <имя>                         - Удалить голову")
	fmt.Println("  LPRINT <имя>                           - Вывести список")
	fmt.Println()

	fmt.Println("ОЧЕРЕДИ:")
	fmt.Println("  QCREATE <имя> <значение>               - Создать очередь")
	fmt.Println("  QPUSH <имя> <значение>                 - Добавить в очередь")
	fmt.Println("  QPOP <имя>                             - Извлечь из очереди")
	fmt.Println("  QPRINT <имя>                           - Вывести очередь")
	fmt.Println()

	fmt.Println("СТЕКИ:")
	fmt.Println("  SCREATE <имя> <значение>               - Создать стек")
	fmt.Println("  SPUSH <имя> <значение>                 - Добавить в стек")
	fmt.Println("  SPOP <имя>                             - Извлечь из стека")
	fmt.Println("  SPRINT <имя>                           - Вывести стек")
	fmt.Println()

	fmt.Println("КРАСНО-ЧЕРНЫЕ ДЕРЕВЬЯ:")
	fmt.Println("  TADD <имя> <значение>                  - Добавить в дерево")
	fmt.Println("  TDEL <имя> <значение>                  - Удалить из дерева")
	fmt.Println("  TFIND <имя> <значение>                 - Найти в дереве")
	fmt.Println("  TPRINT <имя>                           - Вывести дерево")
	fmt.Println()

	fmt.Println("ХЭШ-ТАБЛИЦЫ С ЦЕПОЧКАМИ:")
	fmt.Println("  CHAINHASH_CREATE <имя> <размер>        - создать хэш-таблицу")
	fmt.Println("  CHAINHASH_INSERT <имя> <кл> <зн>       - добавить элемент")
	fmt.Println("  CHAINHASH_REMOVE <имя> <ключ>          - удалить элемент")
	fmt.Println("  CHAINHASH_FIND <имя> <ключ>            - найти элемент")
	fmt.Println("  CHAINHASH_PRINT <имя>                  - вывести таблицу")
	fmt.Println()

	fmt.Println("ХЭШ-ТАБЛИЦЫ СО СВОБОДНОЙ АДРЕСАЦИЕЙ:")
	fmt.Println("  FREEHASH_CREATE <имя> <размер>         - создать хэш-таблицу")
	fmt.Println("  FREEHASH_INSERT <имя> <кл> <зн>        - добавить элемент")
	fmt.Println("  FREEHASH_REMOVE <имя> <ключ>           - удалить элемент")
	fmt.Println("  FREEHASH_FIND <имя> <ключ>             - найти элемент")
	fmt.Println("  FREEHASH_PRINT <имя>                   - вывести таблицу")
	fmt.Println()

	fmt.Println("Примеры:")
	fmt.Println("  ./lab3 --file data.txt --mode text --query 'MCREATE myarray'")
	fmt.Println("  ./lab3 --file data.bin --mode binary --query 'MPUSHEND myarray value1'")
	fmt.Println("  ./lab3 --file data.txt --mode text --query 'CHAINHASH_CREATE mychain 10'")
}

func main() {
	args := os.Args[1:]
	var filename, modeStr, query string
	mode := TEXT

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--file":
			if i+1 < len(args) {
				filename = args[i+1]
				i++
			}
		case "--mode":
			if i+1 < len(args) {
				modeStr = args[i+1]
				switch modeStr {
				case "binary":
					mode = BINARY
				case "text":
					mode = TEXT
				default:
					fmt.Println("Ошибка: неверный режим. Используйте 'text' или 'binary'")
					os.Exit(1)
				}
				i++
			}
		case "--query":
			if i+1 < len(args) {
				query = args[i+1]
				i++
			}
		case "--help":
			printUsage()
			os.Exit(0)
		}
	}

	if filename == "" || modeStr == "" {
		printUsage()
		os.Exit(1)
	}

	db := NewDatabase(filename, mode)
	db.LoadFromFile()

	if query != "" {
		result := db.ExecuteQuery(query)
		if result != "" {
			fmt.Println(result)
		}
		db.SaveToFile()
	} else {
		fmt.Printf("База данных загружена. Режим: %s\n", modeStr)
		fmt.Println("Введите команды (EXIT для выхода):")

		scanner := bufio.NewScanner(os.Stdin)
		for {
			fmt.Print("> ")
			if !scanner.Scan() {
				break
			}

			input := scanner.Text()
			if input == "EXIT" {
				break
			}

			result := db.ExecuteQuery(input)
			if result != "" {
				fmt.Println(result)
			}
		}

		db.SaveToFile()
	}
}

/*
ЛИНТЕРЫ:
1) gofmt -d *.go
gofmt -w *.go - если есть ошибки
2) go vet -all ./...
3) golangci-lint run ./...
*/
