#include "FList.h"
#include <iostream>
#include <string>
using namespace std;
FLNode::FLNode(const string &val, FLNode *next_ptr)
    : data(val), next(next_ptr) {}

string FLNode::getData() const { return data; }

FLNode *FLNode::getNext() const { return next; }

void FLNode::setData(const string &newData) { data = newData; }

void FLNode::setNext(FLNode *newNext) { next = newNext; }

FList::FList() : head(nullptr) {}

FList::FList(const FList &other) : head(nullptr) {
  const FLNode *current = other.head;
  FLNode *last = nullptr;
  while (current != nullptr) {
    FLNode *newNode = new FLNode(current->getData());
    if (head == nullptr) {
      head = newNode;
    } else {
      last->setNext(newNode);
    }
    last = newNode;
    current = current->getNext();
  }
}

FList &FList::operator=(const FList &other) {
  if (this != &other) {
    while (head != nullptr) {
      FLNode *temp = head;
      head = head->getNext();
      delete temp;
    }

    const FLNode *current = other.head;
    FLNode *last = nullptr;
    while (current != nullptr) {
      FLNode *newNode = new FLNode(current->getData());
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

FList::~FList() {
  while (head != nullptr) {
    FLNode *temp = head;
    head = head->getNext();
    delete temp;
  }
}

FLNode *FList::getHead() const { return head; }

void FList::setHead(FLNode *newHead) { head = newHead; }

bool FList::create(const string &data) {
  if (head != nullptr) {
    return false;
  }
  head = new FLNode(data, nullptr);
  return true;
}

FLNode *FList::getByIndex(int index) const {
  const FLNode *address = head;
  int currentIndex = 0;

  while (address != nullptr) {
    if (currentIndex == index) {
      return const_cast<FLNode *>(address);
    }
    address = address->getNext();
    currentIndex++;
  }

  return nullptr;
}

FLNode *FList::getByData(const string &data) const {
  const FLNode *address = head;
  while (address != nullptr) {
    if (address->getData() == data) {
      return const_cast<FLNode *>(address);
    }
    address = address->getNext();
  }

  return nullptr;
}

// Константная версия - возвращает const указатель
const FLNode *FList::getParent(const FLNode *targetNode) const {
  if (head == nullptr || head == targetNode) {
    return head;
  }

  const FLNode *address = head;
  while (address->getNext() != nullptr) {
    if (address->getNext() == targetNode) {
      return address;
    }
    address = address->getNext();
  }

  return nullptr;
}

// Не-константная версия - возвращает не-const указатель
FLNode *FList::getParent(FLNode *targetNode) {
  if (head == nullptr || head == targetNode) {
    return head;
  }

  FLNode *address = head;
  while (address->getNext() != nullptr) {
    if (address->getNext() == targetNode) {
      return address;
    }
    address = address->getNext();
  }

  return nullptr;
}

bool FList::addTail(const string &data) {
  FLNode *newNode = new FLNode(data, nullptr);

  if (head == nullptr) {
    head = newNode;
    return true;
  }

  FLNode *address = head;
  while (address->getNext() != nullptr) {
    address = address->getNext();
  }
  address->setNext(newNode);
  return true;
}

bool FList::addHead(const string &data) {
  FLNode *newNode = new FLNode(data, head);
  head = newNode;
  return true;
}

bool FList::addAfter(FLNode *ptr, const string &data) {
  if (ptr == nullptr)
    return false;

  FLNode *newNode = new FLNode(data, ptr->getNext());
  ptr->setNext(newNode);
  return true;
}

bool FList::addBefore(FLNode *ptr, const string &data) {
  if (ptr == nullptr)
    return false;

  if (head == ptr) {
    addHead(data);
    return true;
  }

  FLNode *parent = getParent(ptr);
  if (parent == nullptr)
    return false;

  FLNode *newNode = new FLNode(data, ptr);
  parent->setNext(newNode);
  return true;
}

bool FList::deleteTail() {
  if (head == nullptr)
    return false;

  if (head->getNext() == nullptr) {
    delete head;
    head = nullptr;
    return true;
  }

  FLNode *address = head;
  while (address->getNext()->getNext() != nullptr) {
    address = address->getNext();
  }

  delete address->getNext();
  address->setNext(nullptr);
  return true;
}

bool FList::deleteHead() {
  if (head == nullptr)
    return false;

  FLNode *address = head->getNext();
  delete head;
  head = address;
  return true;
}

bool FList::deleteAfter(FLNode *ptr) {
  if (ptr == nullptr || ptr->getNext() == nullptr)
    return false;

  FLNode *address = ptr->getNext()->getNext();
  delete ptr->getNext();
  ptr->setNext(address);
  return true;
}

bool FList::deleteBefore(FLNode *ptr) {
  if (head == nullptr || head == ptr) {
    return false;
  }

  if (head->getNext() == ptr) {
    deleteHead();
    return true;
  }

  FLNode *grandParent = getParent(getParent(ptr));
  if (grandParent == nullptr)
    return false;

  FLNode *parent = grandParent->getNext();
  grandParent->setNext(ptr);
  delete parent;
  return true;
}

bool FList::deleteData(const string &data) {
  if (head == nullptr) {
    return false;
  }

  if (head->getData() == data) {
    deleteHead();
    return true;
  }

  const FLNode *address = head;
  while (address->getNext() != nullptr) {
    if (address->getNext()->getData() == data) {
      deleteAfter(const_cast<FLNode *>(address));
      return true;
    }
    address = address->getNext();
  }

  return false;
}

void FList::print() const {
  const FLNode *address = head;
  while (address != nullptr) {
    cout << address->getData() << "\n";
    address = address->getNext();
  }
}