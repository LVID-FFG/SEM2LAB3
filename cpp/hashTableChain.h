#pragma once
#include <algorithm>
#include <iostream>
#include <sstream>
#include <string>
using namespace std;
class Chain {
private:
  string key;
  string data;
  Chain *next;

public:
  explicit Chain(const string &k, const string &d);

  string getKey() const;
  string getData() const;
  Chain *getNext() const;

  void setKey(const string &k);
  void setData(const string &d);
  void setNext(Chain *n);
};

class HashTableChain {
private:
  Chain **table;
  size_t size;

  size_t genHash(const string &key) const;

public:
  explicit HashTableChain(size_t sz);
  explicit HashTableChain(const HashTableChain &other);
  HashTableChain &operator=(const HashTableChain &other);
  ~HashTableChain();

  size_t getSize() const;
  Chain **getTable() const;

  bool insert(const string &key, const string &value);
  bool remove(const string &key);
  string find(const string &key) const;
  string print() const;
};