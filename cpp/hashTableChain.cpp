#include "hashTableChain.h"
using namespace std;
Chain::Chain(const string &k, const string &d)
    : key(k), data(d), next(nullptr) {}

string Chain::getKey() const { return key; }

string Chain::getData() const { return data; }

Chain *Chain::getNext() const { return next; }

void Chain::setKey(const string &k) { key = k; }

void Chain::setData(const string &d) { data = d; }

void Chain::setNext(Chain *n) { next = n; }

HashTableChain::HashTableChain(size_t sz) : size(sz) {
  table = new Chain *[sz];
  fill(table, table + size, nullptr);
}

HashTableChain::HashTableChain(const HashTableChain &other) : size(other.size) {
  table = new Chain *[size];
  fill(table, table + size, nullptr);

  for (size_t i = 0; i < size; i++) {
    const Chain *current = other.table[i];
    if (current != nullptr) {
      table[i] = new Chain(current->getKey(), current->getData());
      Chain *currentDest = table[i];
      current = current->getNext();

      while (current != nullptr) {
        currentDest->setNext(new Chain(current->getKey(), current->getData()));
        currentDest = currentDest->getNext();
        current = current->getNext();
      }
    }
  }
}

HashTableChain &HashTableChain::operator=(const HashTableChain &other) {
  if (this != &other) {
    for (size_t i = 0; i < size; i++) {
      Chain *current = table[i];
      while (current != nullptr) {
        Chain *next = current->getNext();
        delete current;
        current = next;
      }
    }
    delete[] table;

    size = other.size;
    table = new Chain *[size];
    fill(table, table + size, nullptr);

    for (size_t i = 0; i < size; i++) {
      const Chain *current = other.table[i];
      if (current != nullptr) {
        table[i] = new Chain(current->getKey(), current->getData());
        Chain *currentDest = table[i];
        current = current->getNext();

        while (current != nullptr) {
          currentDest->setNext(
              new Chain(current->getKey(), current->getData()));
          currentDest = currentDest->getNext();
          current = current->getNext();
        }
      }
    }
  }
  return *this;
}

HashTableChain::~HashTableChain() {
  for (size_t i = 0; i < size; i++) {
    Chain *current = table[i];
    while (current != nullptr) {
      Chain *next = current->getNext();
      delete current;
      current = next;
    }
  }
  delete[] table;
}

size_t HashTableChain::getSize() const { return size; }

Chain **HashTableChain::getTable() const { return table; }

size_t HashTableChain::genHash(const string &key) const {
  size_t result = 1245;
  for (size_t i = 0; i < key.size(); i++) {
    result += i * key[i] % size;
  }
  return result % size;
}

bool HashTableChain::insert(const string &key, const string &value) {
  size_t hash = genHash(key);

  if (table[hash] == nullptr) {
    table[hash] = new Chain(key, value);
    return true;
  } else {
    Chain *address = table[hash];
    while (address->getNext() != nullptr && address->getKey() != key) {
      address = address->getNext();
    }
    if (address->getKey() == key) {
      address->setData(value);
      return true;
    } else {
      address->setNext(new Chain(key, value));
      return true;
    }
  }
  return false;
}

bool HashTableChain::remove(const string &key) {
  size_t hash = genHash(key);
  Chain *address = table[hash];

  if (address == nullptr) {
    return false;
  }

  if (address->getKey() == key) {
    table[hash] = address->getNext();
    delete address;
    return true;
  }

  const Chain *prev = address;
  address = address->getNext();

  while (address != nullptr && address->getKey() != key) {
    prev = address;
    address = address->getNext();
  }

  if (address == nullptr) {
    return false;
  }

  Chain *deleteChain = const_cast<Chain *>(address);
  const_cast<Chain *>(prev)->setNext(deleteChain->getNext());
  delete deleteChain;
  return true;
}

string HashTableChain::find(const string &key) const {
  size_t hash = genHash(key);
  const Chain *address = table[hash];

  if (address == nullptr) {
    return "";
  }

  while (address != nullptr) {
    if (address->getKey() == key) {
      return address->getData();
    }
    address = address->getNext();
  }

  return "";
}

string HashTableChain::print() const {
  stringstream ss;
  for (size_t i = 0; i < size; i++) {
    ss << "[" << i << "]: ";
    const Chain *current = table[i];
    while (current != nullptr) {
      ss << "(" << current->getKey() << ", " << current->getData() << ")";
      if (current->getNext() != nullptr) {
        ss << " -> ";
      }
      current = current->getNext();
    }
    ss << "\n";
  }
  return ss.str();
}