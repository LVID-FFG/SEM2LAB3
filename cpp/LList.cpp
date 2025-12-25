#include "LList.h"
#include <iostream>
#include <string>
using namespace std;
LLNode::LLNode(const string &val, LLNode *prev, LLNode *nxt)
    : data(val), previous(prev), next(nxt) {}

string LLNode::getData() const { return data; }

LLNode *LLNode::getPrevious() const { return previous; }

LLNode *LLNode::getNext() const { return next; }

void LLNode::setData(const string &newData) { data = newData; }

void LLNode::setPrevious(LLNode *newPrevious) { previous = newPrevious; }

void LLNode::setNext(LLNode *newNext) { next = newNext; }

LList::LList() : tail(nullptr), head(nullptr) {}

LList::LList(const LList &other) : tail(nullptr), head(nullptr) {
  const LLNode *currentOther = other.head;
  LLNode *last = nullptr;

  if (currentOther != nullptr) {
    head = new LLNode(currentOther->getData());
    last = head;
    currentOther = currentOther->getNext();

    while (currentOther != nullptr) {
      LLNode *newNode = new LLNode(currentOther->getData(), last);
      last->setNext(newNode);
      last = newNode;
      currentOther = currentOther->getNext();
    }
    tail = last;
  }
}

LList &LList::operator=(const LList &other) {
  if (this != &other) {
    LLNode *current = head;
    while (current != nullptr) {
      LLNode *next = current->getNext();
      delete current;
      current = next;
    }
    head = nullptr;
    tail = nullptr;

    const LLNode *currentOther = other.head;
    LLNode *last = nullptr;

    if (currentOther != nullptr) {
      head = new LLNode(currentOther->getData());
      last = head;
      currentOther = currentOther->getNext();

      while (currentOther != nullptr) {
        LLNode *newNode = new LLNode(currentOther->getData(), last);
        last->setNext(newNode);
        last = newNode;
        currentOther = currentOther->getNext();
      }
      tail = last;
    }
  }
  return *this;
}

LList::~LList() {
  LLNode *current = head;
  while (current != nullptr) {
    LLNode *next = current->getNext();
    delete current;
    current = next;
  }
}

LLNode *LList::getTail() const { return tail; }

LLNode *LList::getHead() const { return head; }

void LList::setTail(LLNode *newTail) { tail = newTail; }

void LList::setHead(LLNode *newHead) { head = newHead; }

bool LList::create(const string &data) {
  if (head != nullptr) {
    return false;
  }
  head = new LLNode(data, nullptr, nullptr);
  tail = head;
  return true;
}

LLNode *LList::getByIndex(int index) const {
  const LLNode *address = head;
  int currentIndex = 0;

  while (address != nullptr) {
    if (currentIndex == index) {
      return const_cast<LLNode *>(address);
    }
    address = address->getNext();
    currentIndex++;
  }

  return nullptr;
}

LLNode *LList::getByData(const string &data) const {
  const LLNode *address = head;
  while (address != nullptr) {
    if (address->getData() == data) {
      return const_cast<LLNode *>(address);
    }
    address = address->getNext();
  }

  return nullptr;
}

bool LList::addTail(const string &data) {
  LLNode *newNode = new LLNode(data, tail, nullptr);
  if (tail != nullptr) {
    tail->setNext(newNode);
  }
  tail = newNode;

  if (head == nullptr) {
    head = newNode;
  }
  return true;
}

bool LList::addHead(const string &data) {
  LLNode *newNode = new LLNode(data, nullptr, head);

  if (head != nullptr) {
    head->setPrevious(newNode);
  }

  head = newNode;

  if (tail == nullptr) {
    tail = newNode;
  }
  return true;
}

bool LList::addAfter(LLNode *ptr, const string &data) {
  if (ptr == nullptr)
    return false;

  if (ptr->getNext() == nullptr) {
    return addTail(data);
  }

  LLNode *newNode = new LLNode(data, ptr, ptr->getNext());
  ptr->setNext(newNode);
  newNode->getNext()->setPrevious(newNode);
  return true;
}

bool LList::addBefore(LLNode *ptr, const string &data) {
  if (ptr == nullptr)
    return false;

  if (head == ptr) {
    return addHead(data);
  }

  LLNode *newNode = new LLNode(data, ptr->getPrevious(), ptr);
  ptr->getPrevious()->setNext(newNode);
  ptr->setPrevious(newNode);
  return true;
}

bool LList::deleteTail() {
  if (tail == nullptr)
    return false;

  if (tail->getPrevious() == nullptr) {
    delete tail;
    head = nullptr;
    tail = nullptr;
    return true;
  }

  LLNode *newTail = tail->getPrevious();
  newTail->setNext(nullptr);
  delete tail;
  tail = newTail;
  return true;
}

bool LList::deleteHead() {
  if (head == nullptr)
    return false;

  LLNode *newHead = head->getNext();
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

bool LList::deleteAfter(LLNode *ptr) {
  if (ptr == nullptr || ptr->getNext() == nullptr)
    return false;

  if (ptr->getNext() == tail) {
    return deleteTail();
  }

  LLNode *toDelete = ptr->getNext();
  LLNode *newNext = toDelete->getNext();

  ptr->setNext(newNext);
  if (newNext != nullptr) {
    newNext->setPrevious(ptr);
  }

  delete toDelete;
  return true;
}

bool LList::deleteBefore(LLNode *ptr) {
  if (head == nullptr || head == ptr) {
    return false;
  }

  if (ptr->getPrevious() == head) {
    return deleteHead();
  }

  LLNode *toDelete = ptr->getPrevious();
  LLNode *newPrevious = toDelete->getPrevious();

  ptr->setPrevious(newPrevious);
  if (newPrevious != nullptr) {
    newPrevious->setNext(ptr);
  }

  delete toDelete;
  return true;
}

bool LList::deleteData(const string &data) {
  const LLNode *address = head;

  while (address != nullptr) {
    if (address->getData() == data) {
      if (address == head) {
        return deleteHead();
      } else if (address == tail) {
        return deleteTail();
      } else {
        LLNode *nodeToDelete = const_cast<LLNode *>(address);
        nodeToDelete->getPrevious()->setNext(nodeToDelete->getNext());
        nodeToDelete->getNext()->setPrevious(nodeToDelete->getPrevious());
        delete nodeToDelete;
        return true;
      }
    }
    address = address->getNext();
  }

  return false;
}

void LList::print() const {
  const LLNode *address = head;
  while (address != nullptr) {
    cout << address->getData() << "\n";
    address = address->getNext();
  }
}