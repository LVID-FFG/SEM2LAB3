#pragma once
#include <algorithm>
#include <iostream>
#include <sstream>
#include <string>
using namespace std;
class HashTableFree {
private:
  pair<string, string> *table;
  size_t size;

  size_t genHash(const string &key) const;

public:
  explicit HashTableFree(size_t sz);
  explicit HashTableFree(const HashTableFree &other);
  HashTableFree &operator=(const HashTableFree &other);
  ~HashTableFree();

  size_t getSize() const;
  pair<string, string> *getTable() const;

  bool insert(const string &key, const string &value);
  bool remove(const string &key);
  string find(const string &key) const;
  string print() const;
};