#pragma once
#include <string>
using namespace std;
class QNode {
private:
  string data;
  QNode *previous;
  QNode *next;

public:
  explicit QNode(const string &val, QNode *prev = nullptr,
                 QNode *nxt = nullptr);

  string getData() const;
  QNode *getPrevious() const;
  QNode *getNext() const;
  void setData(const string &newData);
  void setPrevious(QNode *newPrevious);
  void setNext(QNode *newNext);
};

class Queue {
private:
  QNode *tail;
  QNode *head;

public:
  explicit Queue();
  explicit Queue(const Queue &other);
  Queue &operator=(const Queue &other);
  ~Queue();

  QNode *getTail() const;
  QNode *getHead() const;
  void setTail(QNode *newTail);
  void setHead(QNode *newHead);

  bool create(const string &data);
  bool push(const string &data);
  bool pop();
  void print() const;
};