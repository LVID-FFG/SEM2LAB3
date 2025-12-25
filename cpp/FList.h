#pragma once
#include <string>
using namespace std;
class FLNode {
private:
  string data;
  FLNode *next;

public:
  explicit FLNode(const string &val, FLNode *next_ptr = nullptr);

  string getData() const;
  FLNode *getNext() const;
  void setData(const string &newData);
  void setNext(FLNode *newNext);
};

class FList {
private:
  FLNode *head;

public:
  explicit FList();
  explicit FList(const FList &other);
  FList &operator=(const FList &other);
  ~FList();

  FLNode *getHead() const;
  void setHead(FLNode *newHead);

  bool create(const string &data);
  FLNode *getByIndex(int index) const;
  FLNode *getByData(const string &data) const;

  const FLNode *getParent(const FLNode *targetNode) const;
  FLNode *getParent(FLNode *targetNode);

  bool addTail(const string &data);
  bool addHead(const string &data);
  bool addAfter(FLNode *ptr, const string &data);
  bool addBefore(FLNode *ptr, const string &data);
  bool deleteTail();
  bool deleteHead();
  bool deleteAfter(FLNode *ptr);
  bool deleteBefore(FLNode *ptr);
  bool deleteData(const string &data);
  void print() const;
};