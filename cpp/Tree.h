#pragma once
#include <cstdint>
#include <sstream>
#include <string>
using namespace std;
constexpr int TREE_PRINT_GAP = 5;
constexpr int INVALID_NODE_VALUE = -1;

enum class Color : uint8_t { RED, BLACK };

class RBNode {
private:
  int data;
  Color color;
  RBNode *parent;
  RBNode *left;
  RBNode *right;

public:
  explicit RBNode(int value, Color nodeColor, RBNode *parentNode,
                  RBNode *leftNode, RBNode *rightNode);

  int getData() const;
  Color getColor() const;
  RBNode *getParent() const;
  RBNode *getLeft() const;
  RBNode *getRight() const;

  void setData(int newData);
  void setColor(Color newColor);
  void setParent(RBNode *newParent);
  void setLeft(RBNode *newLeft);
  void setRight(RBNode *newRight);
};

class RBTree {
private:
  RBNode *root;

public:
  explicit RBTree();
  ~RBTree();

  RBNode *getRoot() const;
  void setRoot(RBNode *newRoot);

  bool add(int value);
  bool remove(int value);
  RBNode *find(int value) const;
  string print() const;

private:
  void leftRotate(RBNode *x);
  void rightRotate(RBNode *x);
  void fixAdd(RBNode *z);
  RBNode *treeMinimum(RBNode *node) const;
  void deleteFix(RBNode *x);
  void transplant(const RBNode *u, RBNode *v);
  void deleteTree(RBNode *node);
  string printTree(const RBNode *node, int space, int gap) const;
  string preOrder(const RBNode *node) const;
  string inOrder(const RBNode *node) const;
  string postOrder(const RBNode *node) const;
  string inWidth(const RBNode *node, bool isRoot) const;
};