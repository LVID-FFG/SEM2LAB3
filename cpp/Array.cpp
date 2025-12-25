#include "Array.h"
#include <iostream>
#include <string>

using namespace std;

Array::Array() : data(nullptr), size(0) {}

Array::Array(const Array &other) : size(other.size) {
  if (other.data == nullptr) {
    data = nullptr;
  } else {
    data = new string[size];
    for (size_t i = 0; i < size; i++) {
      data[i] = other.data[i];
    }
  }
}

Array &Array::operator=(const Array &other) {
  if (this != &other) {
    delete[] data;
    size = other.size;

    if (other.data == nullptr) {
      data = nullptr;
    } else {
      data = new string[size];
      for (size_t i = 0; i < size; i++) {
        data[i] = other.data[i];
      }
    }
  }
  return *this;
}

Array::~Array() { delete[] data; }

size_t Array::getSize() const { return size; }

string *Array::getData() const { return data; }

void Array::setSize(size_t newSize) { size = newSize; }

void Array::setData(string *newData) { data = newData; }

bool Array::pushEnd(const string &value) {
  if (data == nullptr) {
    data = new string[1];
    data[0] = value;
    size = 1;
    return true;
  }

  size_t current_size = size;
  string *new_data = new string[current_size + 1];

  for (size_t i = 0; i < current_size; i++) {
    new_data[i] = data[i];
  }

  new_data[current_size] = value;

  delete[] data;
  data = new_data;
  size = current_size + 1;
  return true;
}

bool Array::push(const string &value, int index) {
  if (data == nullptr) {
    data = new string[1];
    data[0] = value;
    size = 1;
    return true;
  }

  size_t current_size = size;

  if (index < 0 || (size_t)index > current_size) {
    return false;
  }

  if ((size_t)index == current_size) {
    return pushEnd(value);
  } else {
    string *new_data = new string[current_size + 1];

    for (size_t i = 0; i < (size_t)index; i++) {
      new_data[i] = data[i];
    }

    new_data[index] = value;

    for (size_t i = index; i < current_size; i++) {
      new_data[i + 1] = data[i];
    }

    delete[] data;
    data = new_data;
    size = current_size + 1;
    return true;
  }
}

bool Array::remove(int index) {
  if (data == nullptr) {
    return false;
  }

  size_t current_size = size;
  if (index < 0 || (size_t)index >= current_size) {

    return false;
  }

  if (current_size == 1) {
    delete[] data;
    data = nullptr;
    size = 0;
    return true;
  }

  string *new_data = new string[current_size - 1];

  for (size_t i = 0; i < (size_t)index; i++) {
    new_data[i] = data[i];
  }

  for (size_t i = index + 1; i < current_size; i++) {
    new_data[i - 1] = data[i];
  }

  delete[] data;
  data = new_data;
  size = current_size - 1;
  return true;
}

bool Array::swap(const string &value, int index) {
  if (data == nullptr) {
    return false;
  }

  size_t current_size = size;
  if (index < 0 || (size_t)index >= current_size) {
    return false;
  }

  data[index] = value;
  return true;
}

string Array::get(int index) const {
  if (data == nullptr) {

    return "";
  }

  size_t current_size = size;
  if (index < 0 || (size_t)index >= current_size) {
    return "";
  }

  return data[index];
}

void Array::print() const {
  if (data == nullptr) {
    cout << "Массив пуст" << "\n";
    return;
  }

  for (size_t i = 0; i < size; i++) {
    cout << data[i] << " index = " << i << "\n";
  }
}