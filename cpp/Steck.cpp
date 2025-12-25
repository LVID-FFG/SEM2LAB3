#include "Steck.h"
#include <iostream>
#include <string>
using namespace std;
SNode::SNode(const string &val, SNode *next_ptr) : data(val), next(next_ptr) {}

string SNode::getData() const { return data; }

SNode *SNode::getNext() const { return next; }

void SNode::setData(const string &newData) { data = newData; }

void SNode::setNext(SNode *newNext) { next = newNext; }

Stack::Stack() : head(nullptr) {}

Stack::Stack(const Stack &other) : head(nullptr) {
  const SNode *current = other.head;
  SNode *last = nullptr;
  while (current != nullptr) {
    SNode *newNode = new SNode(current->getData());
    if (head == nullptr) {
      head = newNode;
    } else {
      last->setNext(newNode);
    }
    last = newNode;
    current = current->getNext();
  }
}

Stack &Stack::operator=(const Stack &other) {
  if (this != &other) {
    while (head != nullptr) {
      SNode *temp = head;
      head = head->getNext();
      delete temp;
    }

    const SNode *current = other.head;
    SNode *last = nullptr;
    while (current != nullptr) {
      SNode *newNode = new SNode(current->getData());
      if (head == nullptr) {
        head = newNode;
      } else {
        last->setNext(newNode);
      }
      last = newNode;
      current = current->getNext();
    }
  }
  return *this;
}

Stack::~Stack() {
  while (head != nullptr) {
    SNode *temp = head;
    head = head->getNext();
    delete temp;
  }
}

SNode *Stack::getHead() const { return head; }

void Stack::setHead(SNode *newHead) { head = newHead; }

bool Stack::create(const string &data) {
  if (head != nullptr) {
    return false;
  }
  head = new SNode(data, nullptr);
  return true;
}

bool Stack::push(const string &data) {
  SNode *newNode = new SNode(data, head);
  head = newNode;
  return true;
}

bool Stack::pop() {
  if (head == nullptr)
    return false;

  SNode *newHead = head->getNext();
  delete head;
  head = newHead;
  return true;
}

void Stack::print() const {
  const SNode *address = head;
  while (address != nullptr) {
    cout << address->getData() << "\n";
    address = address->getNext();
  }
}