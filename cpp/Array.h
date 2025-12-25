#pragma once
#include <string>
using namespace std;
class Array {
private:
  string *data;
  size_t size;

public:
  explicit Array();
  explicit Array(const Array &other);
  Array &operator=(const Array &other);
  ~Array();

  size_t getSize() const;
  string *getData() const;
  void setSize(size_t newSize);
  void setData(string *newData);

  bool pushEnd(const string &value);
  bool push(const string &value, int index);
  bool remove(int index);
  bool swap(const string &value, int index);
  string get(int index) const;
  void print() const;
};