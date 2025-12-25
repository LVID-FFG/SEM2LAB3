#include "Queue.h"
#include <iostream>
#include <string>
using namespace std;
QNode::QNode(const string &val, QNode *prev, QNode *nxt)
    : data(val), previous(prev), next(nxt) {}

string QNode::getData() const { return data; }

QNode *QNode::getPrevious() const { return previous; }

QNode *QNode::getNext() const { return next; }

void QNode::setData(const string &newData) { data = newData; }

void QNode::setPrevious(QNode *newPrevious) { previous = newPrevious; }

void QNode::setNext(QNode *newNext) { next = newNext; }

Queue::Queue() : tail(nullptr), head(nullptr) {}

Queue::Queue(const Queue &other) : tail(nullptr), head(nullptr) {
  const QNode *currentOther = other.head;
  QNode *last = nullptr;

  if (currentOther != nullptr) {
    head = new QNode(currentOther->getData());
    last = head;
    currentOther = currentOther->getNext();

    while (currentOther != nullptr) {
      QNode *newNode = new QNode(currentOther->getData(), last);
      last->setNext(newNode);
      last = newNode;
      currentOther = currentOther->getNext();
    }
    tail = last;
  }
}

Queue &Queue::operator=(const Queue &other) {
  if (this != &other) {
    QNode *current = head;
    while (current != nullptr) {
      QNode *next = current->getNext();
      delete current;
      current = next;
    }
    head = nullptr;
    tail = nullptr;

    const QNode *currentOther = other.head;
    QNode *last = nullptr;

    if (currentOther != nullptr) {
      head = new QNode(currentOther->getData());
      last = head;
      currentOther = currentOther->getNext();

      while (currentOther != nullptr) {
        QNode *newNode = new QNode(currentOther->getData(), last);
        last->setNext(newNode);
        last = newNode;
        currentOther = currentOther->getNext();
      }
      tail = last;
    }
  }
  return *this;
}

Queue::~Queue() {
  QNode *current = head;
  while (current != nullptr) {
    QNode *next = current->getNext();
    delete current;
    current = next;
  }
}

QNode *Queue::getTail() const { return tail; }

QNode *Queue::getHead() const { return head; }

void Queue::setTail(QNode *newTail) { tail = newTail; }

void Queue::setHead(QNode *newHead) { head = newHead; }

bool Queue::create(const string &data) {
  if (head != nullptr) {
    return false;
  }
  head = new QNode(data, nullptr, nullptr);
  tail = head;
  return true;
}

bool Queue::push(const string &data) {
  QNode *newNode = new QNode(data, tail, nullptr);
  if (tail != nullptr) {
    tail->setNext(newNode);
  }
  tail = newNode;

  if (head == nullptr) {
    head = newNode;
  }
  return true;
}

bool Queue::pop() {
  if (head == nullptr)
    return false;

  QNode *newHead = head->getNext();
  if (newHead != nullptr) {
    newHead->setPrevious(nullptr);
  }
  delete head;
  head = newHead;

  if (head == nullptr) {
    tail = nullptr;
  }
  return true;
}

void Queue::print() const {
  const QNode *address = head;
  while (address != nullptr) {
    cout << address->getData() << "\n";
    address = address->getNext();
  }
}