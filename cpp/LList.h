#pragma once
#include <string>
using namespace std;
class LLNode {
private:
  string data;
  LLNode *previous;
  LLNode *next;

public:
  explicit LLNode(const string &val, LLNode *prev = nullptr,
                  LLNode *nxt = nullptr);

  string getData() const;
  LLNode *getPrevious() const;
  LLNode *getNext() const;
  void setData(const string &newData);
  void setPrevious(LLNode *newPrevious);
  void setNext(LLNode *newNext);
};

class LList {
private:
  LLNode *tail;
  LLNode *head;

public:
  explicit LList();
  explicit LList(const LList &other);
  LList &operator=(const LList &other);
  ~LList();

  LLNode *getTail() const;
  LLNode *getHead() const;
  void setTail(LLNode *newTail);
  void setHead(LLNode *newHead);

  bool create(const string &data);
  LLNode *getByIndex(int index) const;
  LLNode *getByData(const string &data) const;
  bool addTail(const string &data);
  bool addHead(const string &data);
  bool addAfter(LLNode *ptr, const string &data);
  bool addBefore(LLNode *ptr, const string &data);
  bool deleteTail();
  bool deleteHead();
  bool deleteAfter(LLNode *ptr);
  bool deleteBefore(LLNode *ptr);
  bool deleteData(const string &data);
  void print() const;
};