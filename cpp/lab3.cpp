#include <algorithm>
#include <cstring>
#include <fstream>
#include <iostream>
#include <map>
#include <sstream>
#include <string>
#include <vector>

#include "Array.h"
#include "FList.h"
#include "LList.h"
#include "Queue.h"
#include "Steck.h"
#include "Tree.h"
#include "hashTableChain.h"
#include "hashTableFree.h"
using namespace std;
enum class SerializationMode { TEXT, BINARY };

class Database {
private:
  map<string, Array> arrays;
  map<string, FList> flists;
  map<string, LList> llists;
  map<string, Queue> queues;
  map<string, Stack> stacks;
  map<string, RBTree *> trees;
  map<string, HashTableChain *> hashChains;
  map<string, HashTableFree *> hashFrees;

  string filename;
  SerializationMode mode;

public:
  Database(const string &file, SerializationMode serializationMode)
      : filename(file), mode(serializationMode) {}

  ~Database() {
    for (const auto &pair : trees) {
      delete pair.second;
    }
    for (const auto &pair : hashChains) {
      delete pair.second;
    }
    for (const auto &pair : hashFrees) {
      delete pair.second;
    }
  }

  void saveToFile() {
    if (mode == SerializationMode::TEXT) {
      saveToTextFile();
    } else {
      saveToBinaryFile();
    }
  }

  void loadFromFile() {
    if (mode == SerializationMode::TEXT) {
      loadFromTextFile();
    } else {
      loadFromBinaryFile();
    }
  }

private:
  void saveToTextFile() {
    ofstream file(filename);
    if (!file) {
      cout << "Ошибка, невозможно открыть файл " << filename << endl;
      return;
    }

    // Сохраняем массивы
    file << "ARRAYS " << arrays.size() << endl;
    for (const auto &pair : arrays) {
      file << "ARRAY " << pair.first << endl;

      size_t size = pair.second.getSize();
      file << size << endl;

      if (size > 0) {
        for (size_t i = 0; i < size; i++) {
          file << pair.second.get(i) << endl;
        }
      }
    }

    // Сохраняем односвязные списки
    file << "FLISTS " << flists.size() << endl;
    for (const auto &pair : flists) {
      file << "FLIST " << pair.first << endl;

      int count = 0;
      const FLNode *current = pair.second.getHead();
      while (current != nullptr) {
        count++;
        current = current->getNext();
      }

      file << count << endl;
      current = pair.second.getHead();
      while (current != nullptr) {
        file << current->getData() << endl;
        current = current->getNext();
      }
    }

    // Сохраняем двусвязные списки
    file << "LLISTS " << llists.size() << endl;
    for (const auto &pair : llists) {
      file << "LLIST " << pair.first << endl;

      int count = 0;
      const LLNode *current = pair.second.getHead();
      while (current != nullptr) {
        count++;
        current = current->getNext();
      }

      file << count << endl;
      current = pair.second.getHead();
      while (current != nullptr) {
        file << current->getData() << endl;
        current = current->getNext();
      }
    }

    // Сохраняем стеки
    file << "STACKS " << stacks.size() << endl;
    for (const auto &pair : stacks) {
      file << "STACK " << pair.first << endl;

      int count = 0;
      const SNode *current = pair.second.getHead();
      while (current != nullptr) {
        count++;
        current = current->getNext();
      }

      file << count << endl;
      vector<string> temp;
      current = pair.second.getHead();
      while (current != nullptr) {
        temp.push_back(current->getData());
        current = current->getNext();
      }
      for (auto it = temp.rbegin(); it != temp.rend(); ++it) {
        file << *it << endl;
      }
    }

    // Сохраняем очереди
    file << "QUEUES " << queues.size() << endl;
    for (const auto &pair : queues) {
      file << "QUEUE " << pair.first << endl;

      int count = 0;
      const QNode *current = pair.second.getHead();
      while (current != nullptr) {
        count++;
        current = current->getNext();
      }

      file << count << endl;
      current = pair.second.getHead();
      while (current != nullptr) {
        file << current->getData() << endl;
        current = current->getNext();
      }
    }

    // Сохраняем деревья
    file << "TREES " << trees.size() << endl;
    for (const auto &pair : trees) {
      file << "TREE " << pair.first << endl;

      vector<string> treeData;
      saveTreeToString(pair.second->getRoot(), treeData);
      file << treeData.size() << endl;
      for (const auto &data : treeData) {
        file << data << endl;
      }
    }

    // Сохраняем хэш-таблицы с цепочками
    file << "HASHCHAINS " << hashChains.size() << endl;
    for (const auto &pair : hashChains) {
      file << "HASHCHAIN " << pair.first << endl;

      size_t tableSize = pair.second->getSize();
      file << tableSize << endl;

      // Сохраняем все элементы хэш-таблицы
      vector<std::pair<string, string>> elements;
      Chain **table = pair.second->getTable();
      for (size_t i = 0; i < tableSize; i++) {
        const Chain *current = table[i];
        while (current != nullptr) {
          elements.push_back({current->getKey(), current->getData()});
          current = current->getNext();
        }
      }

      file << elements.size() << endl;
      for (const auto &element : elements) {
        file << element.first << endl;
        file << element.second << endl;
      }
    }

    // Сохраняем хэш-таблицы со свободной адресацией
    file << "HASHFREES " << hashFrees.size() << endl;
    for (const auto &pair : hashFrees) {
      file << "HASHFREE " << pair.first << endl;

      size_t tableSize = pair.second->getSize();
      file << tableSize << endl;

      // Сохраняем все непустые элементы
      vector<std::pair<string, string>> elements;
      const std::pair<string, string> *table = pair.second->getTable();
      for (size_t i = 0; i < tableSize; i++) {
        if (table[i].first != "_empty_") {
          elements.push_back({table[i].first, table[i].second});
        }
      }

      file << elements.size() << endl;
      for (const auto &element : elements) {
        file << element.first << endl;
        file << element.second << endl;
      }
    }

    file.close();
    cout << "База данных сохранена в текстовом формате: " << filename << endl;
  }

  void saveTreeToBinary(const RBNode *node, vector<uint8_t> &data) {
    if (node == nullptr) {
      // Маркер nullptr
      uint8_t marker = 0;
      data.push_back(marker);
      return;
    }

    // Маркер валидного узла
    uint8_t marker = 1;
    data.push_back(marker);

    // Данные узла
    int32_t nodeData = node->getData();
    const uint8_t *dataBytes = reinterpret_cast<const uint8_t *>(&nodeData);
    data.insert(data.end(), dataBytes, dataBytes + sizeof(nodeData));

    // Цвет как uint8_t
    uint8_t colorByte = (node->getColor() == Color::RED) ? 0 : 1;
    data.push_back(colorByte);

    // Рекурсивно сохраняем детей
    saveTreeToBinary(node->getLeft(), data);
    saveTreeToBinary(node->getRight(), data);
  }

  RBNode *loadTreeFromBinary(const uint8_t *&dataPtr) {
    uint8_t marker = *dataPtr++;

    if (marker == 0) {
      return nullptr;
    }

    int32_t nodeData;
    memcpy(&nodeData, dataPtr, sizeof(nodeData));
    dataPtr += sizeof(nodeData);

    uint8_t colorByte = *dataPtr++;
    Color color = (colorByte == 0) ? Color::RED : Color::BLACK;

    RBNode *node = new RBNode(nodeData, color, nullptr, nullptr, nullptr);

    node->setLeft(loadTreeFromBinary(dataPtr));
    if (node->getLeft() != nullptr) {
      node->getLeft()->setParent(node);
    }

    node->setRight(loadTreeFromBinary(dataPtr));
    if (node->getRight() != nullptr) {
      node->getRight()->setParent(node);
    }

    return node;
  }

  // Бинарная запись строки
  void writeStringBinary(ofstream &file, const string &str) {
    uint32_t length = static_cast<uint32_t>(str.length());
    file.write(reinterpret_cast<const char *>(&length), sizeof(length));
    file.write(str.data(), length);
  }

  // Бинарное чтение строки
  string readStringBinary(ifstream &file) {
    uint32_t length;
    file.read(reinterpret_cast<char *>(&length), sizeof(length));

    string str(length, '\0');
    if (length > 0) {
      file.read(&str[0], length);
    }
    return str;
  }

  // Переписанная saveToBinaryFile
  void saveToBinaryFile() {
    ofstream file(filename, ios::binary);
    if (!file) {
      cout << "Ошибка, невозможно открыть файл " << filename << endl;
      return;
    }

    // ==================== МАССИВЫ ====================
    uint32_t arrayCount = static_cast<uint32_t>(arrays.size());
    file.write(reinterpret_cast<const char *>(&arrayCount), sizeof(arrayCount));

    for (const auto &pair : arrays) {
      writeStringBinary(file, pair.first);

      uint32_t arraySize = static_cast<uint32_t>(pair.second.getSize());
      file.write(reinterpret_cast<const char *>(&arraySize), sizeof(arraySize));

      for (size_t i = 0; i < pair.second.getSize(); i++) {
        writeStringBinary(file, pair.second.get(i));
      }
    }

    // ==================== FLISTS ====================
    uint32_t flistCount = static_cast<uint32_t>(flists.size());
    file.write(reinterpret_cast<const char *>(&flistCount), sizeof(flistCount));

    for (const auto &pair : flists) {
      writeStringBinary(file, pair.first);

      // Сохраняем элементы списка
      vector<string> elements;
      const FLNode *current = pair.second.getHead();
      while (current != nullptr) {
        elements.push_back(current->getData());
        current = current->getNext();
      }

      uint32_t elementCount = static_cast<uint32_t>(elements.size());
      file.write(reinterpret_cast<const char *>(&elementCount),
                 sizeof(elementCount));

      for (const auto &elem : elements) {
        writeStringBinary(file, elem);
      }
    }

    // ==================== LLISTS ====================
    uint32_t llistCount = static_cast<uint32_t>(llists.size());
    file.write(reinterpret_cast<const char *>(&llistCount), sizeof(llistCount));

    for (const auto &pair : llists) {
      writeStringBinary(file, pair.first);

      vector<string> elements;
      const LLNode *current = pair.second.getHead();
      while (current != nullptr) {
        elements.push_back(current->getData());
        current = current->getNext();
      }

      uint32_t elementCount = static_cast<uint32_t>(elements.size());
      file.write(reinterpret_cast<const char *>(&elementCount),
                 sizeof(elementCount));

      for (const auto &elem : elements) {
        writeStringBinary(file, elem);
      }
    }

    // ==================== СТЕКИ ====================
    uint32_t stackCount = static_cast<uint32_t>(stacks.size());
    file.write(reinterpret_cast<const char *>(&stackCount), sizeof(stackCount));

    for (const auto &pair : stacks) {
      writeStringBinary(file, pair.first);

      vector<string> elements;
      const SNode *current = pair.second.getHead();
      while (current != nullptr) {
        elements.push_back(current->getData());
        current = current->getNext();
      }

      uint32_t elementCount = static_cast<uint32_t>(elements.size());
      file.write(reinterpret_cast<const char *>(&elementCount),
                 sizeof(elementCount));

      // Стек сохраняем в обратном порядке
      for (auto it = elements.rbegin(); it != elements.rend(); ++it) {
        writeStringBinary(file, *it);
      }
    }

    // ==================== ОЧЕРЕДИ ====================
    uint32_t queueCount = static_cast<uint32_t>(queues.size());
    file.write(reinterpret_cast<const char *>(&queueCount), sizeof(queueCount));

    for (const auto &pair : queues) {
      writeStringBinary(file, pair.first);

      vector<string> elements;
      const QNode *current = pair.second.getHead();
      while (current != nullptr) {
        elements.push_back(current->getData());
        current = current->getNext();
      }

      uint32_t elementCount = static_cast<uint32_t>(elements.size());
      file.write(reinterpret_cast<const char *>(&elementCount),
                 sizeof(elementCount));

      for (const auto &elem : elements) {
        writeStringBinary(file, elem);
      }
    }

    // ==================== ДЕРЕВЬЯ ====================
    uint32_t treeCount = static_cast<uint32_t>(trees.size());
    file.write(reinterpret_cast<const char *>(&treeCount), sizeof(treeCount));

    for (const auto &pair : trees) {
      writeStringBinary(file, pair.first);

      vector<uint8_t> treeData;
      saveTreeToBinary(pair.second->getRoot(), treeData);

      uint32_t treeDataSize = static_cast<uint32_t>(treeData.size());
      file.write(reinterpret_cast<const char *>(&treeDataSize),
                 sizeof(treeDataSize));

      if (!treeData.empty()) {
        file.write(reinterpret_cast<const char *>(treeData.data()),
                   treeDataSize);
      }
    }

    // ==================== HASHCHAINS ====================
    uint32_t hashChainCount = static_cast<uint32_t>(hashChains.size());
    file.write(reinterpret_cast<const char *>(&hashChainCount),
               sizeof(hashChainCount));

    for (const auto &pair : hashChains) {
      writeStringBinary(file, pair.first);

      // Размер таблицы
      uint32_t tableSize = static_cast<uint32_t>(pair.second->getSize());
      file.write(reinterpret_cast<const char *>(&tableSize), sizeof(tableSize));

      // Собираем все элементы
      vector<std::pair<string, string>> elements;
      Chain **table = pair.second->getTable();
      for (size_t i = 0; i < tableSize; i++) {
        const Chain *current = table[i];
        while (current != nullptr) {
          elements.push_back({current->getKey(), current->getData()});
          current = current->getNext();
        }
      }

      uint32_t elementCount = static_cast<uint32_t>(elements.size());
      file.write(reinterpret_cast<const char *>(&elementCount),
                 sizeof(elementCount));

      for (const auto &elem : elements) {
        writeStringBinary(file, elem.first);
        writeStringBinary(file, elem.second);
      }
    }

    // ==================== HASHFREES ====================
    uint32_t hashFreeCount = static_cast<uint32_t>(hashFrees.size());
    file.write(reinterpret_cast<const char *>(&hashFreeCount),
               sizeof(hashFreeCount));

    for (const auto &pair : hashFrees) {
      writeStringBinary(file, pair.first);

      uint32_t tableSize = static_cast<uint32_t>(pair.second->getSize());
      file.write(reinterpret_cast<const char *>(&tableSize), sizeof(tableSize));

      // Собираем непустые элементы
      vector<std::pair<string, string>> elements;
      const std::pair<string, string> *table = pair.second->getTable();
      for (size_t i = 0; i < tableSize; i++) {
        if (table[i].first != "_empty_") {
          elements.push_back({table[i].first, table[i].second});
        }
      }

      uint32_t elementCount = static_cast<uint32_t>(elements.size());
      file.write(reinterpret_cast<const char *>(&elementCount),
                 sizeof(elementCount));

      for (const auto &elem : elements) {
        writeStringBinary(file, elem.first);
        writeStringBinary(file, elem.second);
      }
    }

    file.close();
    cout << "База данных сохранена в бинарном формате: " << filename << endl;
  }
  void loadFromTextFile() {
    ifstream file(filename);
    if (!file) {
      cout << "Файл " << filename << " не найден, создан новый файл" << endl;
      return;
    }

    string section;
    int count;

    while (file >> section) {
      if (section == "ARRAYS") {
        file >> count;
        for (int i = 0; i < count; i++) {
          string type, name;
          file >> type >> name;

          int size;
          file >> size;
          file.ignore();

          Array arr;
          if (size > 0) {
            for (int j = 0; j < size; j++) {
              string value;
              getline(file, value);
              arr.pushEnd(value);
            }
          }
          arrays[name] = arr;
        }
      } else if (section == "FLISTS") {
        file >> count;
        for (int i = 0; i < count; i++) {
          string type, name;
          file >> type >> name;

          int elementCount;
          file >> elementCount;
          file.ignore();

          FList flist;
          if (elementCount > 0) {
            vector<string> elements;
            for (int j = 0; j < elementCount; j++) {
              string data;
              getline(file, data);
              elements.push_back(data);
            }
            if (!elements.empty()) {
              flist.create(elements[0]);
              for (size_t j = 1; j < elements.size(); j++) {
                flist.addTail(elements[j]);
              }
            }
          }
          flists[name] = flist;
        }
      } else if (section == "LLISTS") {
        file >> count;
        for (int i = 0; i < count; i++) {
          string type, name;
          file >> type >> name;

          int elementCount;
          file >> elementCount;
          file.ignore();

          LList llist;
          if (elementCount > 0) {
            string data;
            getline(file, data);
            llist.create(data);

            for (int j = 1; j < elementCount; j++) {
              getline(file, data);
              llist.addTail(data);
            }
          }
          llists[name] = llist;
        }
      } else if (section == "STACKS") {
        file >> count;
        for (int i = 0; i < count; i++) {
          string type, name;
          file >> type >> name;

          int elementCount;
          file >> elementCount;
          file.ignore();

          Stack stack;
          if (elementCount > 0) {
            vector<string> temp(elementCount);
            for (int j = 0; j < elementCount; j++) {
              getline(file, temp[j]);
            }
            stack.create(temp[elementCount - 1]);
            for (int j = elementCount - 2; j >= 0; j--) {
              stack.push(temp[j]);
            }
          }
          stacks[name] = stack;
        }
      } else if (section == "QUEUES") {
        file >> count;
        for (int i = 0; i < count; i++) {
          string type, name;
          file >> type >> name;

          int elementCount;
          file >> elementCount;
          file.ignore();

          Queue queue;
          if (elementCount > 0) {
            string data;
            getline(file, data);
            queue.create(data);

            for (int j = 1; j < elementCount; j++) {
              getline(file, data);
              queue.push(data);
            }
          }
          queues[name] = queue;
        }
      } else if (section == "TREES") {
        file >> count;
        for (int i = 0; i < count; i++) {
          string type, name;
          file >> type >> name;

          int elementCount;
          file >> elementCount;
          file.ignore();

          auto tree = new RBTree();
          if (elementCount > 0) {
            vector<string> treeData(elementCount);
            for (int j = 0; j < elementCount; j++) {
              getline(file, treeData[j]);
            }
            int index = 0;
            tree->setRoot(loadTreeFromString(treeData, 0, index));
          }
          trees[name] = tree;
        }
      } else if (section == "HASHCHAINS") {
        file >> count;
        for (int i = 0; i < count; i++) {
          string type, name;
          file >> type >> name;

          size_t tableSize;
          file >> tableSize;
          file.ignore();

          auto hashTable = new HashTableChain(tableSize);

          int elementCount;
          file >> elementCount;
          file.ignore();

          for (int j = 0; j < elementCount; j++) {
            string key, value;
            getline(file, key);
            getline(file, value);
            hashTable->insert(key, value);
          }
          hashChains[name] = hashTable;
        }
      } else if (section == "HASHFREES") {
        file >> count;
        for (int i = 0; i < count; i++) {
          string type, name;
          file >> type >> name;

          size_t tableSize;
          file >> tableSize;
          file.ignore();

          auto hashTable = new HashTableFree(tableSize);

          int elementCount;
          file >> elementCount;
          file.ignore();

          for (int j = 0; j < elementCount; j++) {
            string key, value;
            getline(file, key);
            getline(file, value);
            hashTable->insert(key, value);
          }
          hashFrees[name] = hashTable;
        }
      }
    }

    file.close();
    cout << "База данных загружена из текстового файла: " << filename << endl;
  }

  void loadFromBinaryFile() {
    ifstream file(filename, ios::binary);
    if (!file) {
      cout << "Файл " << filename << " не найден, создан новый файл" << endl;
      return;
    }

    // ==================== МАССИВЫ ====================
    uint32_t arrayCount;
    file.read(reinterpret_cast<char *>(&arrayCount), sizeof(arrayCount));

    for (uint32_t i = 0; i < arrayCount; ++i) {
      string name = readStringBinary(file);

      uint32_t arraySize;
      file.read(reinterpret_cast<char *>(&arraySize), sizeof(arraySize));

      Array arr;
      for (uint32_t j = 0; j < arraySize; ++j) {
        string element = readStringBinary(file);
        arr.pushEnd(element);
      }
      arrays[name] = arr;
    }

    // ==================== FLISTS ====================
    uint32_t flistCount;
    file.read(reinterpret_cast<char *>(&flistCount), sizeof(flistCount));

    for (uint32_t i = 0; i < flistCount; ++i) {
      string name = readStringBinary(file);

      uint32_t elementCount;
      file.read(reinterpret_cast<char *>(&elementCount), sizeof(elementCount));

      FList flist;
      if (elementCount > 0) {
        vector<string> elements(elementCount);
        for (uint32_t j = 0; j < elementCount; ++j) {
          elements[j] = readStringBinary(file);
        }

        flist.create(elements[0]);
        for (size_t j = 1; j < elements.size(); ++j) {
          flist.addTail(elements[j]);
        }
      }
      flists[name] = flist;
    }

    // ==================== LLISTS ====================
    uint32_t llistCount;
    file.read(reinterpret_cast<char *>(&llistCount), sizeof(llistCount));

    for (uint32_t i = 0; i < llistCount; ++i) {
      string name = readStringBinary(file);

      uint32_t elementCount;
      file.read(reinterpret_cast<char *>(&elementCount), sizeof(elementCount));

      LList llist;
      if (elementCount > 0) {
        vector<string> elements(elementCount);
        for (uint32_t j = 0; j < elementCount; ++j) {
          elements[j] = readStringBinary(file);
        }

        llist.create(elements[0]);
        for (size_t j = 1; j < elements.size(); ++j) {
          llist.addTail(elements[j]);
        }
      }
      llists[name] = llist;
    }

    // ==================== СТЕКИ ====================
    uint32_t stackCount;
    file.read(reinterpret_cast<char *>(&stackCount), sizeof(stackCount));

    for (uint32_t i = 0; i < stackCount; ++i) {
      string name = readStringBinary(file);

      uint32_t elementCount;
      file.read(reinterpret_cast<char *>(&elementCount), sizeof(elementCount));

      Stack stack;
      if (elementCount > 0) {
        vector<string> elements(elementCount);
        for (uint32_t j = 0; j < elementCount; ++j) {
          elements[elementCount - 1 - j] =
              readStringBinary(file); // Читаем в обратном порядке
        }

        stack.create(elements[0]);
        for (size_t j = 1; j < elements.size(); ++j) {
          stack.push(elements[j]);
        }
      }
      stacks[name] = stack;
    }

    // ==================== ОЧЕРЕДИ ====================
    uint32_t queueCount;
    file.read(reinterpret_cast<char *>(&queueCount), sizeof(queueCount));

    for (uint32_t i = 0; i < queueCount; ++i) {
      string name = readStringBinary(file);

      uint32_t elementCount;
      file.read(reinterpret_cast<char *>(&elementCount), sizeof(elementCount));

      Queue queue;
      if (elementCount > 0) {
        vector<string> elements(elementCount);
        for (uint32_t j = 0; j < elementCount; ++j) {
          elements[j] = readStringBinary(file);
        }

        queue.create(elements[0]);
        for (size_t j = 1; j < elements.size(); ++j) {
          queue.push(elements[j]);
        }
      }
      queues[name] = queue;
    }

    // ==================== ДЕРЕВЬЯ ====================
    uint32_t treeCount;
    file.read(reinterpret_cast<char *>(&treeCount), sizeof(treeCount));

    for (uint32_t i = 0; i < treeCount; ++i) {
      string name = readStringBinary(file);

      uint32_t treeDataSize;
      file.read(reinterpret_cast<char *>(&treeDataSize), sizeof(treeDataSize));

      RBTree *tree = new RBTree();
      if (treeDataSize > 0) {
        vector<uint8_t> treeData(treeDataSize);
        file.read(reinterpret_cast<char *>(treeData.data()), treeDataSize);

        const uint8_t *dataPtr = treeData.data();
        tree->setRoot(loadTreeFromBinary(dataPtr));
      }
      trees[name] = tree;
    }

    // ==================== HASHCHAINS ====================
    uint32_t hashChainCount;
    file.read(reinterpret_cast<char *>(&hashChainCount),
              sizeof(hashChainCount));

    for (uint32_t i = 0; i < hashChainCount; ++i) {
      string name = readStringBinary(file);

      uint32_t tableSize;
      file.read(reinterpret_cast<char *>(&tableSize), sizeof(tableSize));

      HashTableChain *hashTable = new HashTableChain(tableSize);

      uint32_t elementCount;
      file.read(reinterpret_cast<char *>(&elementCount), sizeof(elementCount));

      for (uint32_t j = 0; j < elementCount; ++j) {
        string key = readStringBinary(file);
        string value = readStringBinary(file);
        hashTable->insert(key, value);
      }
      hashChains[name] = hashTable;
    }

    // ==================== HASHFREES ====================
    uint32_t hashFreeCount;
    file.read(reinterpret_cast<char *>(&hashFreeCount), sizeof(hashFreeCount));

    for (uint32_t i = 0; i < hashFreeCount; ++i) {
      string name = readStringBinary(file);

      uint32_t tableSize;
      file.read(reinterpret_cast<char *>(&tableSize), sizeof(tableSize));

      HashTableFree *hashTable = new HashTableFree(tableSize);

      uint32_t elementCount;
      file.read(reinterpret_cast<char *>(&elementCount), sizeof(elementCount));

      for (uint32_t j = 0; j < elementCount; ++j) {
        string key = readStringBinary(file);
        string value = readStringBinary(file);
        hashTable->insert(key, value);
      }
      hashFrees[name] = hashTable;
    }

    file.close();
    cout << "База данных загружена из бинарного файла: " << filename << endl;
  }
  void saveTreeToString(const RBNode *node, vector<string> &result) {
    if (node == nullptr) {
      result.push_back("NULL");
      return;
    }

    result.push_back(to_string(node->getData()));
    result.push_back((node->getColor() == Color::RED) ? "RED" : "BLACK");

    saveTreeToString(node->getLeft(), result);
    saveTreeToString(node->getRight(), result);
  }

  RBNode *loadTreeFromString(const vector<string> &data, int index,
                             int &newIndex) {
    if (index >= data.size() || data[index] == "NULL") {
      newIndex = index + 1;
      return nullptr;
    }

    int nodeData = stoi(data[index]);
    string colorStr = data[index + 1];

    RBNode *node =
        new RBNode(nodeData, (colorStr == "RED") ? Color::RED : Color::BLACK,
                   nullptr, nullptr, nullptr);

    node->setLeft(loadTreeFromString(data, index + 2, newIndex));
    if (node->getLeft() != nullptr) {
      node->getLeft()->setParent(node);
    }

    node->setRight(loadTreeFromString(data, newIndex, newIndex));
    if (node->getRight() != nullptr) {
      node->getRight()->setParent(node);
    }

    return node;
  }

public:
  string executeQuery(const string &query) {
    vector<string> tokens;
    stringstream ss(query);
    string token;

    while (ss >> token) {
      tokens.push_back(token);
    }

    if (tokens.empty())
      return "Ошибка, запрос пуст";

    string command = tokens[0];
    transform(command.begin(), command.end(), command.begin(), ::toupper);

    // ==================== МАССИВЫ ====================
    if (command == "MCREATE" && tokens.size() == 2) {
      string name = tokens[1];
      arrays.try_emplace(name);
      return "Массив создан: " + name;
    } else if (command == "MSIZE" && tokens.size() == 2) {
      string name = tokens[1];
      if (arrays.find(name) == arrays.end()) {
        return "Массив не найден";
      }
      size_t size = arrays[name].getSize();
      return "Размер массива: " + to_string(size);
    } else if (command == "MPUSHEND" && tokens.size() == 3) {
      string name = tokens[1];
      string value = tokens[2];

      auto it = arrays.find(name);
      if (it == arrays.end()) {
        arrays.try_emplace(name, Array());
        it = arrays.find(name);
      }
      if (!it->second.pushEnd(value)) {
        return "Не удалось добавить элемент в конец массива";
      }
      return "Добавлено в массив " + name + ": " + value;
    } else if (command == "MPUSH" && tokens.size() == 4) {
      string name = tokens[1];
      int index = stoi(tokens[2]);
      string value = tokens[3];

      auto it = arrays.find(name);
      if (it == arrays.end()) {
        arrays.try_emplace(name, Array());
        it = arrays.find(name);
      }
      if (!it->second.push(value, index)) {
        return "Не удалось добавить элемент в массив по индексу " +
               to_string(index);
      }
      return "Добавлено в массив " + name + " по индексу " + to_string(index) +
             ": " + value;
    } else if (command == "MDEL" && tokens.size() == 3) {
      string name = tokens[1];
      int index = stoi(tokens[2]);

      if (arrays.find(name) == arrays.end()) {
        return "Массив не найден";
      }
      if (!arrays[name].remove(index)) {
        return "Не удалось удалить элемент из массива по индексу " +
               to_string(index);
      }
      return "Удален элемент из массива " + name + " по индексу " +
             to_string(index);
    } else if (command == "MSWAP" && tokens.size() == 4) {
      string name = tokens[1];
      string value = tokens[2];
      int index = stoi(tokens[3]);

      if (arrays.find(name) == arrays.end()) {
        return "Массив не найден";
      }
      if (!arrays[name].swap(value, index)) {
        return "Не удалось заменить элемент в массиве по индексу " +
               to_string(index);
      }
      return "Заменен элемент в массиве " + name + " по индексу " +
             to_string(index) + " на: " + value;
    } else if (command == "MGET" && tokens.size() == 3) {
      string name = tokens[1];
      int index = stoi(tokens[2]);

      if (arrays.find(name) == arrays.end()) {
        return "Массив не найден";
      }
      string value = arrays[name].get(index);
      if (value.empty()) {
        return "Не удалось получить элемент массива " + name + " по индексу " +
               to_string(index);
      }
      return "Элемент массива " + name + "[" + to_string(index) +
             "] = " + value;
    } else if (command == "MPRINT" && tokens.size() == 2) {
      string name = tokens[1];
      if (arrays.find(name) == arrays.end()) {
        return "Массив не найден";
      }
      arrays[name].print();
      return "Вывод массива " + name;
    }

    // ==================== ОДНОСВЯЗНЫЕ СПИСКИ ====================
    else if (command == "FCREATE" && tokens.size() == 3) {
      string name = tokens[1];
      string value = tokens[2];
      if (!flists[name].create(value)) {
        return "Не удалось создать список (возможно, уже существует)";
      }
      return "Односвязный список создан: " + name + " с элементом: " + value;
    } else if (command == "FGETINDEX" && tokens.size() == 3) {
      string name = tokens[1];
      int index = stoi(tokens[2]);

      if (flists.find(name) == flists.end()) {
        return "Список не найден";
      }
      const FLNode *node = flists[name].getByIndex(index);
      if (node == nullptr) {
        return "Элемент с индексом " + to_string(index) + " не найден";
      }
      return "Элемент списка " + name + "[" + to_string(index) +
             "] = " + node->getData();
    } else if (command == "FGETDATA" && tokens.size() == 3) {
      string name = tokens[1];
      string value = tokens[2];

      if (flists.find(name) == flists.end()) {
        return "Список не найден";
      }
      const FLNode *node = flists[name].getByData(value);
      if (node == nullptr) {
        return "Элемент со значением '" + value + "' не найден";
      }
      return "Найден элемент: " + node->getData();
    } else if (command == "FADDTAIL" && tokens.size() == 3) {
      string name = tokens[1];
      string value = tokens[2];

      if (flists.find(name) == flists.end()) {
        return "Список не найден";
      }
      if (!flists[name].addTail(value)) {
        return "Не удалось добавить элемент в конец списка";
      }
      return "Добавлен в конец списка " + name + ": " + value;
    } else if (command == "FADDHEAD" && tokens.size() == 3) {
      string name = tokens[1];
      string value = tokens[2];

      if (flists.find(name) == flists.end()) {
        return "Список не найден";
      }
      if (!flists[name].addHead(value)) {
        return "Не удалось добавить элемент в начало списка";
      }
      return "Добавлен в начало списка " + name + ": " + value;
    } else if (command == "FADDAFTERINDEX" && tokens.size() == 4) {
      string name = tokens[1];
      int targetIndex = stoi(tokens[2]);
      string value = tokens[3];

      if (flists.find(name) == flists.end()) {
        return "Список не найден";
      }
      FLNode *targetNode = flists[name].getByIndex(targetIndex);
      if (targetNode == nullptr) {
        return "Целевой элемент не найден";
      }
      if (!flists[name].addAfter(targetNode, value)) {
        return "Не удалось добавить элемент после указанного";
      }
      return "Добавлен после индекса " + to_string(targetIndex) + " в список " +
             name + ": " + value;
    } else if (command == "FADDAFTERDATA" && tokens.size() == 4) {
      string name = tokens[1];
      string targetValue = tokens[2];
      string value = tokens[3];

      if (flists.find(name) == flists.end()) {
        return "Список не найден";
      }
      FLNode *targetNode = flists[name].getByData(targetValue);
      if (targetNode == nullptr) {
        return "Целевой элемент не найден";
      }
      if (!flists[name].addAfter(targetNode, value)) {
        return "Не удалось добавить элемент после указанного";
      }
      return "Добавлен после '" + targetValue + "' в список " + name + ": " +
             value;
    } else if (command == "FADDBEFOREINDEX" && tokens.size() == 4) {
      string name = tokens[1];
      int targetIndex = stoi(tokens[2]);
      string value = tokens[3];

      if (flists.find(name) == flists.end()) {
        return "Список не найден";
      }
      FLNode *targetNode = flists[name].getByIndex(targetIndex);
      if (targetNode == nullptr) {
        return "Целевой элемент не найден";
      }
      if (!flists[name].addBefore(targetNode, value)) {
        return "Не удалось добавить элемент до указанного";
      }
      return "Добавлен до индекса " + to_string(targetIndex) + " в список " +
             name + ": " + value;
    } else if (command == "FADDBEFOREDATA" && tokens.size() == 4) {
      string name = tokens[1];
      string targetValue = tokens[2];
      string value = tokens[3];

      if (flists.find(name) == flists.end()) {
        return "Список не найден";
      }
      FLNode *targetNode = flists[name].getByData(targetValue);
      if (targetNode == nullptr) {
        return "Целевой элемент не найден";
      }
      if (!flists[name].addBefore(targetNode, value)) {
        return "Не удалось добавить элемент до указанного";
      }
      return "Добавлен до '" + targetValue + "' в список " + name + ": " +
             value;
    } else if (command == "FDELTAIL" && tokens.size() == 2) {
      string name = tokens[1];
      if (flists.find(name) == flists.end()) {
        return "Список не найден";
      }
      if (!flists[name].deleteTail()) {
        return "Не удалось удалить хвост списка (список пуст)";
      }
      return "Удален хвост списка " + name;
    } else if (command == "FDELHEAD" && tokens.size() == 2) {
      string name = tokens[1];
      if (flists.find(name) == flists.end()) {
        return "Список не найден";
      }
      if (!flists[name].deleteHead()) {
        return "Не удалось удалить голову списка (список пуст)";
      }
      return "Удалена голова списка " + name;
    } else if (command == "FDELAFTERINDEX" && tokens.size() == 3) {
      string name = tokens[1];
      int targetIndex = stoi(tokens[2]);

      if (flists.find(name) == flists.end()) {
        return "Список не найден";
      }
      FLNode *targetNode = flists[name].getByIndex(targetIndex);
      if (targetNode == nullptr) {
        return "Целевой элемент не найден";
      }
      if (!flists[name].deleteAfter(targetNode)) {
        return "Не удалось удалить элемент после указанного (элемент последний "
               "или не найден)";
      }
      return "Удален элемент после индекса " + to_string(targetIndex) +
             " в списке " + name;
    } else if (command == "FDELAFTERDATA" && tokens.size() == 3) {
      string name = tokens[1];
      string targetValue = tokens[2];

      if (flists.find(name) == flists.end()) {
        return "Список не найден";
      }
      FLNode *targetNode = flists[name].getByData(targetValue);
      if (targetNode == nullptr) {
        return "Целевой элемент не найден";
      }
      if (!flists[name].deleteAfter(targetNode)) {
        return "Не удалось удалить элемент после указанного (элемент последний "
               "или не найден)";
      }
      return "Удален элемент после '" + targetValue + "' в списке " + name;
    } else if (command == "FDELBEFOREINDEX" && tokens.size() == 3) {
      string name = tokens[1];
      int targetIndex = stoi(tokens[2]);

      if (flists.find(name) == flists.end()) {
        return "Список не найден";
      }
      FLNode *targetNode = flists[name].getByIndex(targetIndex);
      if (targetNode == nullptr) {
        return "Целевой элемент не найден";
      }
      if (!flists[name].deleteBefore(targetNode)) {
        return "Не удалось удалить элемент до указанного (элемент первый или "
               "не найден)";
      }
      return "Удален элемент до индекса " + to_string(targetIndex) +
             " в списке " + name;
    } else if (command == "FDELBEFOREDATA" && tokens.size() == 3) {
      string name = tokens[1];
      string targetValue = tokens[2];

      if (flists.find(name) == flists.end()) {
        return "Список не найден";
      }
      FLNode *targetNode = flists[name].getByData(targetValue);
      if (targetNode == nullptr) {
        return "Целевой элемент не найден";
      }
      if (!flists[name].deleteBefore(targetNode)) {
        return "Не удалось удалить элемент до указанного (элемент первый или "
               "не найден)";
      }
      return "Удален элемент до '" + targetValue + "' в списке " + name;
    } else if (command == "FDELDATA" && tokens.size() == 3) {
      string name = tokens[1];
      string value = tokens[2];
      if (flists.find(name) == flists.end()) {
        return "Список не найден";
      }
      if (!flists[name].deleteData(value)) {
        return "Элемент '" + value + "' не найден в списке " + name;
      }
      return "Удален элемент '" + value + "' из списка " + name;
    } else if (command == "FPRINT" && tokens.size() == 2) {
      string name = tokens[1];
      if (flists.find(name) == flists.end()) {
        return "Список не найден";
      }
      flists[name].print();
      return "Вывод списка " + name;
    }

    // ==================== ДВУСВЯЗНЫЕ СПИСКИ ====================
    else if (command == "LCREATE" && tokens.size() == 3) {
      string name = tokens[1];
      string value = tokens[2];
      if (!llists[name].create(value)) {
        return "Не удалось создать список (возможно, уже существует)";
      }
      return "Двусвязный список создан: " + name + " с элементом: " + value;
    } else if (command == "LGETINDEX" && tokens.size() == 3) {
      string name = tokens[1];
      int index = stoi(tokens[2]);

      if (llists.find(name) == llists.end()) {
        return "Список не найден";
      }
      const LLNode *node = llists[name].getByIndex(index);
      if (node == nullptr) {
        return "Элемент с индексом " + to_string(index) + " не найден";
      }
      return "Элемент списка " + name + "[" + to_string(index) +
             "] = " + node->getData();
    } else if (command == "LGETDATA" && tokens.size() == 3) {
      string name = tokens[1];
      string value = tokens[2];

      if (llists.find(name) == llists.end()) {
        return "Список не найден";
      }
      const LLNode *node = llists[name].getByData(value);
      if (node == nullptr) {
        return "Элемент со значением '" + value + "' не найден";
      }
      return "Найден элемент: " + node->getData();
    } else if (command == "LADDTAIL" && tokens.size() == 3) {
      string name = tokens[1];
      string value = tokens[2];

      if (llists.find(name) == llists.end()) {
        return "Список не найден";
      }
      if (!llists[name].addTail(value)) {
        return "Не удалось добавить элемент в конец списка";
      }
      return "Добавлен в конец списка " + name + ": " + value;
    } else if (command == "LADDHEAD" && tokens.size() == 3) {
      string name = tokens[1];
      string value = tokens[2];

      if (llists.find(name) == llists.end()) {
        return "Список не найден";
      }
      if (!llists[name].addHead(value)) {
        return "Не удалось добавить элемент в начало списка";
      }
      return "Добавлен в начало списка " + name + ": " + value;
    } else if (command == "LADDAFTERINDEX" && tokens.size() == 4) {
      string name = tokens[1];
      int targetIndex = stoi(tokens[2]);
      string value = tokens[3];

      if (llists.find(name) == llists.end()) {
        return "Список не найден";
      }
      LLNode *targetNode = llists[name].getByIndex(targetIndex);
      if (targetNode == nullptr) {
        return "Целевой элемент не найден";
      }
      if (!llists[name].addAfter(targetNode, value)) {
        return "Не удалось добавить элемент после указанного";
      }
      return "Добавлен после индекса " + to_string(targetIndex) + " в список " +
             name + ": " + value;
    } else if (command == "LADDAFTERDATA" && tokens.size() == 4) {
      string name = tokens[1];
      string targetValue = tokens[2];
      string value = tokens[3];

      if (llists.find(name) == llists.end()) {
        return "Список не найден";
      }
      LLNode *targetNode = llists[name].getByData(targetValue);
      if (targetNode == nullptr) {
        return "Целевой элемент не найден";
      }
      if (!llists[name].addAfter(targetNode, value)) {
        return "Не удалось добавить элемент после указанного";
      }
      return "Добавлен после '" + targetValue + "' в список " + name + ": " +
             value;
    } else if (command == "LADDBEFOREINDEX" && tokens.size() == 4) {
      string name = tokens[1];
      int targetIndex = stoi(tokens[2]);
      string value = tokens[3];

      if (llists.find(name) == llists.end()) {
        return "Список не найден";
      }
      LLNode *targetNode = llists[name].getByIndex(targetIndex);
      if (targetNode == nullptr) {
        return "Целевой элемент не найден";
      }
      if (!llists[name].addBefore(targetNode, value)) {
        return "Не удалось добавить элемент до указанного";
      }
      return "Добавлен до индекса " + to_string(targetIndex) + " в список " +
             name + ": " + value;
    } else if (command == "LADDBEFOREDATA" && tokens.size() == 4) {
      string name = tokens[1];
      string targetValue = tokens[2];
      string value = tokens[3];

      if (llists.find(name) == llists.end()) {
        return "Список не найден";
      }
      LLNode *targetNode = llists[name].getByData(targetValue);
      if (targetNode == nullptr) {
        return "Целевой элемент не найден";
      }
      if (!llists[name].addBefore(targetNode, value)) {
        return "Не удалось добавить элемент до указанного";
      }
      return "Добавлен до '" + targetValue + "' в список " + name + ": " +
             value;
    } else if (command == "LDELTAIL" && tokens.size() == 2) {
      string name = tokens[1];
      if (llists.find(name) == llists.end()) {
        return "Список не найден";
      }
      if (!llists[name].deleteTail()) {
        return "Не удалось удалить хвост списка (список пуст)";
      }
      return "Удален хвост списка " + name;
    } else if (command == "LDELHEAD" && tokens.size() == 2) {
      string name = tokens[1];
      if (llists.find(name) == llists.end()) {
        return "Список не найден";
      }
      if (!llists[name].deleteHead()) {
        return "Не удалось удалить голову списка (список пуст)";
      }
      return "Удалена голова списка " + name;
    } else if (command == "LDELAFTERINDEX" && tokens.size() == 3) {
      string name = tokens[1];
      int targetIndex = stoi(tokens[2]);

      if (llists.find(name) == llists.end()) {
        return "Список не найден";
      }
      LLNode *targetNode = llists[name].getByIndex(targetIndex);
      if (targetNode == nullptr) {
        return "Целевой элемент не найден";
      }
      if (!llists[name].deleteAfter(targetNode)) {
        return "Не удалось удалить элемент после указанного (элемент последний "
               "или не найден)";
      }
      return "Удален элемент после индекса " + to_string(targetIndex) +
             " в списке " + name;
    } else if (command == "LDELAFTERDATA" && tokens.size() == 3) {
      string name = tokens[1];
      string targetValue = tokens[2];

      if (llists.find(name) == llists.end()) {
        return "Список не найден";
      }
      LLNode *targetNode = llists[name].getByData(targetValue);
      if (targetNode == nullptr) {
        return "Целевой элемент не найден";
      }
      if (!llists[name].deleteAfter(targetNode)) {
        return "Не удалось удалить элемент после указанного (элемент последний "
               "или не найден)";
      }
      return "Удален элемент после '" + targetValue + "' в списке " + name;
    } else if (command == "LDELBEFOREINDEX" && tokens.size() == 3) {
      string name = tokens[1];
      int targetIndex = stoi(tokens[2]);

      if (llists.find(name) == llists.end()) {
        return "Список не найден";
      }
      LLNode *targetNode = llists[name].getByIndex(targetIndex);
      if (targetNode == nullptr) {
        return "Целевой элемент не найден";
      }
      if (!llists[name].deleteBefore(targetNode)) {
        return "Не удалось удалить элемент до указанного (элемент первый или "
               "не найден)";
      }
      return "Удален элемент до индекса " + to_string(targetIndex) +
             " в списке " + name;
    } else if (command == "LDELBEFOREDATA" && tokens.size() == 3) {
      string name = tokens[1];
      string targetValue = tokens[2];

      if (llists.find(name) == llists.end()) {
        return "Список не найден";
      }
      LLNode *targetNode = llists[name].getByData(targetValue);
      if (targetNode == nullptr) {
        return "Целевой элемент не найден";
      }
      if (!llists[name].deleteBefore(targetNode)) {
        return "Не удалось удалить элемент до указанного (элемент первый или "
               "не найден)";
      }
      return "Удален элемент до '" + targetValue + "' в списке " + name;
    } else if (command == "LDELDATA" && tokens.size() == 3) {
      string name = tokens[1];
      string value = tokens[2];
      if (llists.find(name) == llists.end()) {
        return "Список не найден";
      }
      if (!llists[name].deleteData(value)) {
        return "Элемент '" + value + "' не найден в списке " + name;
      }
      return "Удален элемент '" + value + "' из списка " + name;
    } else if (command == "LPRINT" && tokens.size() == 2) {
      string name = tokens[1];
      if (llists.find(name) == llists.end()) {
        return "Список не найден";
      }
      llists[name].print();
      return "Вывод списка " + name;
    }

    // ==================== ОЧЕРЕДИ ====================
    else if (command == "QCREATE" && tokens.size() == 3) {
      string name = tokens[1];
      string value = tokens[2];
      if (!queues[name].create(value)) {
        return "Не удалось создать очередь (возможно, уже существует)";
      }
      return "Очередь создана: " + name + " с элементом: " + value;
    } else if (command == "QPUSH" && tokens.size() == 3) {
      string name = tokens[1];
      string value = tokens[2];

      if (queues.find(name) == queues.end()) {
        return "Очередь не найдена";
      }
      if (!queues[name].push(value)) {
        return "Не удалось добавить элемент в очередь";
      }
      return "Добавлено в очередь " + name + ": " + value;
    } else if (command == "QPOP" && tokens.size() == 2) {
      string name = tokens[1];
      if (queues.find(name) == queues.end() ||
          queues[name].getHead() == nullptr) {
        return "Очередь не существует или пуста";
      }
      string value = queues[name].getHead()->getData();
      if (!queues[name].pop()) {
        return "Не удалось извлечь элемент из очереди";
      }
      return "Извлечено из очереди " + name + ": " + value;
    } else if (command == "QPRINT" && tokens.size() == 2) {
      string name = tokens[1];
      if (queues.find(name) == queues.end()) {
        return "Очередь не найдена";
      }
      queues[name].print();
      return "Вывод очереди " + name;
    }

    // ==================== СТЕКИ ====================
    else if (command == "SCREATE" && tokens.size() == 3) {
      string name = tokens[1];
      string value = tokens[2];

      if (stacks.find(name) != stacks.end()) {
        return "Стек с таким именем уже существует";
      }
      if (!stacks[name].create(value)) {
        return "Не удалось создать стек";
      }
      return "Стек создан: " + name + " с элементом: " + value;
    } else if (command == "SPUSH" && tokens.size() == 3) {
      string name = tokens[1];
      string value = tokens[2];

      if (stacks.find(name) == stacks.end()) {
        return "Стек не найден";
      }
      if (!stacks[name].push(value)) {
        return "Не удалось добавить элемент в стек";
      }
      return "Добавлено в стек " + name + ": " + value;
    } else if (command == "SPOP" && tokens.size() == 2) {
      string name = tokens[1];
      if (stacks.find(name) == stacks.end() ||
          stacks[name].getHead() == nullptr) {
        return "Стек пуст или не существует";
      }
      string value = stacks[name].getHead()->getData();
      if (!stacks[name].pop()) {
        return "Не удалось извлечь элемент из стека";
      }
      return "Извлечено из стека " + name + ": " + value;
    } else if (command == "SPRINT" && tokens.size() == 2) {
      string name = tokens[1];
      if (stacks.find(name) == stacks.end()) {
        return "Стек не найден";
      }
      stacks[name].print();
      return "Вывод стека " + name;
    }

    // ==================== ДЕРЕВЬЯ ====================
    else if (command == "TADD" && tokens.size() == 3) {
      string name = tokens[1];
      int value = stoi(tokens[2]);

      auto it = trees.find(name);
      if (it == trees.end()) {
        trees.try_emplace(name, new RBTree()); // Используем try_emplace
        it = trees.find(name);
      }
      if (!it->second->add(value)) {
        return "Не удалось добавить элемент в дерево (возможно, уже "
               "существует)";
      }
      return "Добавлено в дерево " + name + ": " + to_string(value);
    } else if (command == "TDEL" && tokens.size() == 3) {
      string name = tokens[1];
      int value = stoi(tokens[2]);

      if (trees.find(name) == trees.end()) {
        return "Дерево не найдено";
      }
      if (!trees[name]->remove(value)) {
        return "Не удалось удалить элемент из дерева (элемент не найден)";
      }
      return "Удалено из дерева " + name + ": " + to_string(value);
    } else if (command == "TFIND" && tokens.size() == 3) {
      string name = tokens[1];
      int value = stoi(tokens[2]);

      if (trees.find(name) == trees.end()) {
        return "Дерево не найдено";
      }
      const RBNode *node = trees[name]->find(value);
      if (node == nullptr) {
        return "Узел " + to_string(value) + " не найден в дереве " + name;
      }
      return "Узел " + to_string(value) + " найден в дереве " + name;
    } else if (command == "TPRINT" && tokens.size() == 2) {
      string name = tokens[1];
      if (trees.find(name) == trees.end()) {
        return "Дерево не найдено";
      }
      string treeOutput = trees[name]->print();
      cout << treeOutput;
      return "Вывод дерева " + name;
    }

    // ==================== ХЭШ-ТАБЛИЦЫ С ЦЕПОЧКАМИ ====================
    else if (command == "CHAINHASH_CREATE" && tokens.size() == 3) {
      string name = tokens[1];
      size_t size = stoi(tokens[2]);

      if (hashChains.find(name) != hashChains.end()) {
        delete hashChains[name];
      }
      hashChains[name] = new HashTableChain(size);
      return "Хэш-таблица с цепочками создана: " + name + " размером " +
             to_string(size);
    } else if (command == "CHAINHASH_INSERT" && tokens.size() == 4) {
      string name = tokens[1];
      string key = tokens[2];
      string value = tokens[3];

      if (hashChains.find(name) == hashChains.end()) {
        return "Хэш-таблица с цепочками не найдена: " + name;
      }
      if (!hashChains[name]->insert(key, value)) {
        return "Не удалось добавить элемент в хэш-таблицу";
      }
      return "Добавлено в хэш-таблицу " + name + ": ключ='" + key +
             "', значение='" + value + "'";
    } else if (command == "CHAINHASH_REMOVE" && tokens.size() == 3) {
      string name = tokens[1];
      string key = tokens[2];

      if (hashChains.find(name) == hashChains.end()) {
        return "Хэш-таблица с цепочками не найдена: " + name;
      }
      if (!hashChains[name]->remove(key)) {
        return "Элемент с ключом '" + key + "' не найден в хэш-таблице";
      }
      return "Удаление из хэш-таблицы " + name + ": ключ='" + key + "'";
    } else if (command == "CHAINHASH_FIND" && tokens.size() == 3) {
      string name = tokens[1];
      string key = tokens[2];

      if (hashChains.find(name) == hashChains.end()) {
        return "Хэш-таблица с цепочками не найдена: " + name;
      }
      string result = hashChains[name]->find(key);
      if (result.empty()) {
        return "Элемент с ключом '" + key + "' не найден в хэш-таблице";
      }
      return "Элемент найден, data = " + result;
    } else if (command == "CHAINHASH_PRINT" && tokens.size() == 2) {
      string name = tokens[1];

      if (hashChains.find(name) == hashChains.end()) {
        return "Хэш-таблица с цепочками не найдена: " + name;
      }
      string tableOutput = hashChains[name]->print();
      cout << tableOutput;
      return "Вывод хэш-таблицы " + name;
    }

    // ==================== ХЭШ-ТАБЛИЦЫ СО СВОБОДНОЙ АДРЕСАЦИЕЙ
    // ====================
    else if (command == "FREEHASH_CREATE" && tokens.size() == 3) {
      string name = tokens[1];
      size_t size = stoi(tokens[2]);

      if (hashFrees.find(name) != hashFrees.end()) {
        delete hashFrees[name];
      }
      hashFrees[name] = new HashTableFree(size); // Простое присваивание
      return "Хэш-таблица со свободной адресацией создана: " + name +
             " размером " + to_string(size);
    } else if (command == "FREEHASH_INSERT" && tokens.size() == 4) {
      string name = tokens[1];
      string key = tokens[2];
      string value = tokens[3];

      if (hashFrees.find(name) == hashFrees.end()) {
        return "Хэш-таблица со свободной адресацией не найдена: " + name;
      }
      if (!hashFrees[name]->insert(key, value)) {
        return "Не удалось добавить элемент в хэш-таблицу (таблица "
               "переполнена)";
      }
      return "Добавлено в хэш-таблицу " + name + ": ключ='" + key +
             "', значение='" + value + "'";
    } else if (command == "FREEHASH_REMOVE" && tokens.size() == 3) {
      string name = tokens[1];
      string key = tokens[2];

      if (hashFrees.find(name) == hashFrees.end()) {
        return "Хэш-таблица со свободной адресацией не найдена: " + name;
      }
      if (!hashFrees[name]->remove(key)) {
        return "Элемент с ключом '" + key + "' не найден в хэш-таблице";
      }
      return "Удаление из хэш-таблицы " + name + ": ключ='" + key + "'";
    } else if (command == "FREEHASH_FIND" && tokens.size() == 3) {
      string name = tokens[1];
      string key = tokens[2];

      if (hashFrees.find(name) == hashFrees.end()) {
        return "Хэш-таблица со свободной адресацией не найдена: " + name;
      }
      string result = hashFrees[name]->find(key);
      if (result.empty()) {
        return "Элемент с ключом '" + key + "' не найден в хэш-таблице";
      }
      return "Элемент найден, data = " + result;
    } else if (command == "FREEHASH_PRINT" && tokens.size() == 2) {
      string name = tokens[1];

      if (hashFrees.find(name) == hashFrees.end()) {
        return "Хэш-таблица со свободной адресацией не найдена: " + name;
      }
      string tableOutput = hashFrees[name]->print();
      cout << tableOutput;
      return "Вывод хэш-таблицы " + name;
    }

    else {
      return "Ошибка, неизвестная команда или неправильные аргументы";
    }
  }
};

void printUsage() {
  cout << "Использование: ./lab3 --file <имя_файла> --mode <text|binary> "
          "[--query '<команда>']"
       << endl;
  cout << endl;

  cout << "МАССИВЫ:" << endl;
  cout << "  MCREATE <имя>                          - Создать массив" << endl;
  cout << "  MSIZE <имя>                            - Получить размер массива"
       << endl;
  cout << "  MPUSHEND <имя> <значение>              - Добавить в конец массива"
       << endl;
  cout << "  MPUSH <имя> <индекс> <значение>        - Добавить по индексу"
       << endl;
  cout << "  MDEL <имя> <индекс>                    - Удалить по индексу"
       << endl;
  cout << "  MSWAP <имя> <значение> <индекс>        - Заменить элемент по "
          "индексу"
       << endl;
  cout << "  MGET <имя> <индекс>                    - Получить элемент по "
          "индексу"
       << endl;
  cout << "  MPRINT <имя>                           - Вывести массив" << endl;
  cout << endl;

  cout << "ОДНОСВЯЗНЫЕ СПИСКИ:" << endl;
  cout << "  FCREATE <имя> <значение>               - Создать список" << endl;
  cout << "  FGETINDEX <имя> <индекс>               - Получить значение "
          "по индексу"
       << endl;
  cout << "  FGETDATA <имя> <значение>              - Найти узел по значению"
       << endl;
  cout << "  FADDTAIL <имя> <значение>              - Добавить в конец" << endl;
  cout << "  FADDHEAD <имя> <значение>              - Добавить в начало"
       << endl;
  cout << "  FADDAFTERINDEX <имя> <индекс> <знач>   - Добавить после индекса"
       << endl;
  cout << "  FADDAFTERDATA <имя> <знач> <нов_знач>  - Добавить после значения"
       << endl;
  cout << "  FADDBEFOREINDEX <имя> <индекс> <знач>  - Добавить до индекса"
       << endl;
  cout << "  FADDBEFOREDATA <имя> <знач> <нов_знач> - Добавить до значения"
       << endl;
  cout << "  FDELTAIL <имя>                         - Удалить хвост" << endl;
  cout << "  FDELHEAD <имя>                         - Удалить голову" << endl;
  cout << "  FDELAFTERINDEX <имя> <индекс>          - Удалить после индекса"
       << endl;
  cout << "  FDELAFTERDATA <имя> <значение>         - Удалить после значения"
       << endl;
  cout << "  FDELBEFOREINDEX <имя> <индекс>         - Удалить до индекса"
       << endl;
  cout << "  FDELBEFOREDATA <имя> <значение>        - Удалить до значения"
       << endl;
  cout << "  FDELDATA <имя> <значение>              - Удалить по значению"
       << endl;
  cout << "  FPRINT <имя>                           - Вывести список" << endl;
  cout << endl;

  cout << "ДВУСВЯЗНЫЕ СПИСКИ:" << endl;
  cout << "  LCREATE <имя> <значение>               - Создать список" << endl;
  cout << "  LGETINDEX <имя> <индекс>               - Получить значение "
          "по индексу"
       << endl;
  cout << "  LGETDATA <имя> <значение>              - Найти узел по значению"
       << endl;
  cout << "  LADDTAIL <имя> <значение>              - Добавить в конец" << endl;
  cout << "  LADDHEAD <имя> <значение>              - Добавить в начало"
       << endl;
  cout << "  LADDAFTERINDEX <имя> <индекс> <знач>   - Добавить после индекса"
       << endl;
  cout << "  LADDAFTERDATA <имя> <знач> <нов_знач>  - Добавить после значения"
       << endl;
  cout << "  LADDBEFOREINDEX <имя> <индекс> <знач>  - Добавить до индекса"
       << endl;
  cout << "  LADDBEFOREDATA <имя> <знач> <нов_знач> - Добавить до значения"
       << endl;
  cout << "  LDELTAIL <имя>                         - Удалить хвост" << endl;
  cout << "  LDELHEAD <имя>                         - Удалить голову" << endl;
  cout << "  LDELAFTERINDEX <имя> <индекс>          - Удалить после индекса"
       << endl;
  cout << "  LDELAFTERDATA <имя> <значение>         - Удалить после значения"
       << endl;
  cout << "  LDELBEFOREINDEX <имя> <индекс>         - Удалить до индекса"
       << endl;
  cout << "  LDELBEFOREDATA <имя> <значение>        - Удалить до значения"
       << endl;
  cout << "  LDELDATA <имя> <значение>              - Удалить по значению"
       << endl;
  cout << "  LPRINT <имя>                           - Вывести список" << endl;
  cout << endl;

  cout << "ОЧЕРЕДИ:" << endl;
  cout << "  QCREATE <имя> <значение>               - Создать очередь" << endl;
  cout << "  QPUSH <имя> <значение>                 - Добавить в очередь"
       << endl;
  cout << "  QPOP <имя>                             - Извлечь из очереди"
       << endl;
  cout << "  QPRINT <имя>                           - Вывести очередь" << endl;
  cout << endl;

  cout << "СТЕКИ:" << endl;
  cout << "  SCREATE <имя> <значение>               - Создать стек" << endl;
  cout << "  SPUSH <имя> <значение>                 - Добавить в стек" << endl;
  cout << "  SPOP <имя>                             - Извлечь из стека" << endl;
  cout << "  SPRINT <имя>                           - Вывести стек" << endl;
  cout << endl;

  cout << "КРАСНО-ЧЕРНЫЕ ДЕРЕВЬЯ:" << endl;
  cout << "  TADD <имя> <значение>                  - Добавить в дерево"
       << endl;
  cout << "  TDEL <имя> <значение>                  - Удалить из дерева"
       << endl;
  cout << "  TFIND <имя> <значение>                 - Найти в дереве" << endl;
  cout << "  TPRINT <имя>                           - Вывести дерево" << endl;
  cout << endl;

  cout << "ХЭШ-ТАБЛИЦЫ С ЦЕПОЧКАМИ:" << endl;
  cout << "  CHAINHASH_CREATE <имя> <размер>        - создать хэш-таблицу"
       << endl;
  cout << "  CHAINHASH_INSERT <имя> <кл> <зн>       - добавить элемент" << endl;
  cout << "  CHAINHASH_REMOVE <имя> <ключ>          - удалить элемент" << endl;
  cout << "  CHAINHASH_FIND <имя> <ключ>            - найти элемент" << endl;
  cout << "  CHAINHASH_PRINT <имя>                  - вывести таблицу" << endl;
  cout << endl;

  cout << "ХЭШ-ТАБЛИЦЫ СО СВОБОДНОЙ АДРЕСАЦИЕЙ:" << endl;
  cout << "  FREEHASH_CREATE <имя> <размер>         - создать хэш-таблицу"
       << endl;
  cout << "  FREEHASH_INSERT <имя> <кл> <зн>        - добавить элемент" << endl;
  cout << "  FREEHASH_REMOVE <имя> <ключ>           - удалить элемент" << endl;
  cout << "  FREEHASH_FIND <имя> <ключ>             - найти элемент" << endl;
  cout << "  FREEHASH_PRINT <имя>                   - вывести таблицу" << endl;
  cout << endl;

  cout << "Примеры:" << endl;
  cout << "  ./lab3 --file data.txt --mode text --query 'MCREATE myarray'"
       << endl;
  cout << "  ./lab3 --file data.bin --mode binary --query 'MPUSHEND "
          "myarray value1'"
       << endl;
  cout << "  ./lab3 --file data.txt --mode text --query 'CHAINHASH_CREATE "
          "mychain 10'"
       << endl;
}

int main(int argc, const char *argv[]) {
  string filename;
  string modeStr;
  string query;
  SerializationMode mode = SerializationMode::TEXT;

  for (int i = 1; i < argc; i++) {
    string arg = argv[i];
    if (arg == "--file" && i + 1 < argc) {
      filename = argv[++i];
    } else if (arg == "--mode" && i + 1 < argc) {
      modeStr = argv[++i];
      if (modeStr == "binary") {
        mode = SerializationMode::BINARY;
      } else if (modeStr == "text") {
        mode = SerializationMode::TEXT;
      } else {
        cout << "Ошибка: неверный режим. Используйте 'text' или 'binary'"
             << endl;
        return 1;
      }
    } else if (arg == "--query" && i + 1 < argc) {
      query = argv[++i];
    } else if (arg == "--help") {
      printUsage();
      return 0;
    }
  }

  if (filename.empty() || modeStr.empty()) {
    printUsage();
    return 1;
  }

  Database db(filename, mode);
  db.loadFromFile();

  if (!query.empty()) {
    string result = db.executeQuery(query);
    cout << result << endl;
    db.saveToFile();
  } else {
    cout << "База данных загружена. Режим: " << modeStr << endl;
    cout << "Введите команды (EXIT для выхода):" << endl;

    string input;
    while (true) {
      cout << "> ";
      getline(cin, input);

      if (input == "EXIT") {
        break;
      }

      string result = db.executeQuery(input);
      cout << result << endl;
    }

    db.saveToFile();
  }

  return 0;
}

/*
g++ -o lab3 lab3.cpp Array.cpp FList.cpp hashTableChain.cpp hashTableFree.cpp
Queue.cpp Steck.cpp Tree.cpp LList.cpp

ЛИНТЕРЫ:
1) clang-format -i *.cpp *.h
clang-format --dry-run --Werror *.cpp *.h - если есть ошибки
2) cppcheck --enable=warning,style,performance,portability --suppress=missingInclude --inline-suppr .

*/