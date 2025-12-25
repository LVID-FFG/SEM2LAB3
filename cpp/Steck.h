#pragma once
#include <string>
using namespace std;
class SNode {
private:
  string data;
  SNode *next;

public:
  explicit SNode(const string &val, SNode *next_ptr = nullptr);

  string getData() const;
  SNode *getNext() const;
  void setData(const string &newData);
  void setNext(SNode *newNext);
};

class Stack {
private:
  SNode *head;

public:
  explicit Stack();
  explicit Stack(const Stack &other);
  Stack &operator=(const Stack &other);
  ~Stack();

  SNode *getHead() const;
  void setHead(SNode *newHead);

  bool create(const string &data);
  bool push(const string &data);
  bool pop();
  void print() const;
};