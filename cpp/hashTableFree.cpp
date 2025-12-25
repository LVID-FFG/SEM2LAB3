#include "hashTableFree.h"
using namespace std;
HashTableFree::HashTableFree(size_t sz) : size(sz) {
  table = new pair<string, string>[sz];
  for (size_t i = 0; i < size; i++) {
    table[i].first = "_empty_";
  }
}

HashTableFree::HashTableFree(const HashTableFree &other) : size(other.size) {
  table = new pair<string, string>[size];
  for (size_t i = 0; i < size; i++) {
    table[i] = other.table[i];
  }
}

HashTableFree &HashTableFree::operator=(const HashTableFree &other) {
  if (this != &other) {
    delete[] table;
    size = other.size;
    table = new pair<string, string>[size];
    for (size_t i = 0; i < size; i++) {
      table[i] = other.table[i];
    }
  }
  return *this;
}

HashTableFree::~HashTableFree() { delete[] table; }

size_t HashTableFree::getSize() const { return size; }

pair<string, string> *HashTableFree::getTable() const { return table; }

size_t HashTableFree::genHash(const string &key) const {
  size_t result = 1245;
  for (size_t i = 0; i < key.size(); i++) {
    result += i * key[i] % size;
  }
  return result % size;
}

bool HashTableFree::insert(const string &key, const string &value) {
  size_t hash = genHash(key);
  size_t startIndex = hash;
  size_t i = 0;

  const size_t MAX_ITERATIONS = size * 2; // Максимум 2 обхода таблицы

  // Ищем подходящее место
  while (i < MAX_ITERATIONS) {
    size_t index = (startIndex + i) % size;

    // Если нашли тот же ключ - обновляем
    if (table[index].first == key) {
      table[index].second = value;
      return true;
    }

    // Если нашли пустое место - вставляем
    if (table[index].first == "_empty_") {
      table[index] = {key, value};
      return true;
    }

    i++;
  }

  // Таблица полностью заполнена или не найдено места
  return false;
}

bool HashTableFree::remove(const string &key) {
  size_t hash = genHash(key);

  if (table[hash].first == key) {
    table[hash].first = "_empty_";
    return true;
  } else {
    size_t i = 1;
    while (true) {
      size_t index = (hash + i) % size;

      if (table[index].first == key) {
        table[index].first = "_empty_";
        return true;
      }

      i++;
      if (i > size * 2) {
        return false;
      }
    }
  }
  return false;
}

string HashTableFree::find(const string &key) const {
  size_t hash = genHash(key);
  size_t startIndex = hash;
  size_t i = 0;

  const size_t MAX_ITERATIONS = size * 2;

  while (i < MAX_ITERATIONS) {
    size_t index = (startIndex + i) % size;

    if (table[index].first == key) {
      return table[index].second;
    }

    // Если нашли пустое место - значит ключа нет
    if (table[index].first == "_empty_") {
      return "";
    }

    i++;
  }

  return "";
}

string HashTableFree::print() const {
  stringstream ss;
  for (size_t i = 0; i < size; i++) {
    ss << "[" << i << "]: ";
    if (table[i].first == "_empty_") {
      ss << "empty";
    } else {
      ss << "(" << table[i].first << ", " << table[i].second << ")";
    }
    ss << "\n";
  }
  return ss.str();
}