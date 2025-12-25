#include "Tree.h"
#include <iostream>
using namespace std;
RBNode::RBNode(int value, Color nodeColor, RBNode *parentNode, RBNode *leftNode,
               RBNode *rightNode)
    : data(value), color(nodeColor), parent(parentNode), left(leftNode),
      right(rightNode) {}

int RBNode::getData() const { return data; }

Color RBNode::getColor() const { return color; }

RBNode *RBNode::getParent() const { return parent; }

RBNode *RBNode::getLeft() const { return left; }

RBNode *RBNode::getRight() const { return right; }

void RBNode::setData(int newData) { data = newData; }

void RBNode::setColor(Color newColor) { color = newColor; }

void RBNode::setParent(RBNode *newParent) { parent = newParent; }

void RBNode::setLeft(RBNode *newLeft) { left = newLeft; }

void RBNode::setRight(RBNode *newRight) { right = newRight; }

RBTree::RBTree() : root(nullptr) {}

RBTree::~RBTree() { deleteTree(root); }

RBNode *RBTree::getRoot() const { return root; }

void RBTree::setRoot(RBNode *newRoot) { root = newRoot; }

void RBTree::leftRotate(RBNode *x) {
  RBNode *y = x->getRight();
  x->setRight(y->getLeft());
  if (y->getLeft() != nullptr) {
    y->getLeft()->setParent(x);
  }
  y->setParent(x->getParent());
  if (x->getParent() == nullptr) {
    root = y;
  } else {
    if (x == x->getParent()->getLeft()) {
      x->getParent()->setLeft(y);
    } else {
      x->getParent()->setRight(y);
    }
  }
  y->setLeft(x);
  x->setParent(y);
}

void RBTree::rightRotate(RBNode *x) {
  RBNode *y = x->getLeft();
  x->setLeft(y->getRight());
  if (y->getRight() != nullptr) {
    y->getRight()->setParent(x);
  }
  y->setParent(x->getParent());
  if (x->getParent() == nullptr) {
    root = y;
  } else {
    if (x == x->getParent()->getLeft()) {
      x->getParent()->setLeft(y);
    } else {
      x->getParent()->setRight(y);
    }
  }
  y->setRight(x);
  x->setParent(y);
}

void RBTree::fixAdd(RBNode *z) {
  while (z->getParent() != nullptr &&
         z->getParent()->getColor() == Color::RED) {
    if (z->getParent()->getParent() == nullptr) {
      break;
    }

    if (z->getParent() == z->getParent()->getParent()->getLeft()) {
      RBNode *y = z->getParent()->getParent()->getRight();

      if (y != nullptr && y->getColor() == Color::RED) {
        z->getParent()->setColor(Color::BLACK);
        y->setColor(Color::BLACK);
        z->getParent()->getParent()->setColor(Color::RED);
        z = z->getParent()->getParent();
      } else {
        if (z == z->getParent()->getRight()) {
          z = z->getParent();
          leftRotate(z);
        }
        z->getParent()->setColor(Color::BLACK);
        z->getParent()->getParent()->setColor(Color::RED);
        rightRotate(z->getParent()->getParent());
      }
    } else {
      RBNode *y = z->getParent()->getParent()->getLeft();

      if (y != nullptr && y->getColor() == Color::RED) {
        z->getParent()->setColor(Color::BLACK);
        y->setColor(Color::BLACK);
        z->getParent()->getParent()->setColor(Color::RED);
        z = z->getParent()->getParent();
      } else {
        if (z == z->getParent()->getLeft()) {
          z = z->getParent();
          rightRotate(z);
        }
        z->getParent()->setColor(Color::BLACK);
        z->getParent()->getParent()->setColor(Color::RED);
        leftRotate(z->getParent()->getParent());
      }
    }

    if (z == root) {
      break;
    }
  }
  root->setColor(Color::BLACK);
}

bool RBTree::add(int value) {
  RBNode *newNode =
      new RBNode(value, Color::RED, nullptr, nullptr, nullptr); // Убрано auto
  if (root == nullptr) {
    newNode->setColor(Color::BLACK);
    root = newNode;
    return true;
  }

  RBNode *address = root;
  while (true) {
    if (value < address->getData()) {
      if (address->getLeft() == nullptr) {
        newNode->setParent(address);
        address->setLeft(newNode);
        fixAdd(newNode);
        return true;
      } else {
        address = address->getLeft();
      }
    } else if (value > address->getData()) {
      if (address->getRight() == nullptr) {
        newNode->setParent(address);
        address->setRight(newNode);
        fixAdd(newNode);
        return true;
      } else {
        address = address->getRight();
      }
    } else {
      delete newNode;
      return false;
    }
  }
}

RBNode *RBTree::find(int value) const {
  RBNode *address = root;
  while (address != nullptr) {
    if (value == address->getData()) {
      return address;
    } else if (value < address->getData()) {
      address = address->getLeft();
    } else {
      address = address->getRight();
    }
  }

  return nullptr;
}

RBNode *RBTree::treeMinimum(RBNode *node) const {
  if (node == nullptr)
    return nullptr;
  RBNode *address = node;
  while (address->getLeft() != nullptr) {
    address = address->getLeft();
  }
  return address;
}

void RBTree::deleteFix(RBNode *x) {
  while (x != root && (x == nullptr || x->getColor() == Color::BLACK)) {
    if (x == nullptr)
      break;

    if (x == x->getParent()->getLeft()) {
      RBNode *w = x->getParent()->getRight();

      // Убрана проверка if (w == nullptr) так как она всегда false после
      // предыдущих проверок

      if (w->getColor() == Color::RED) {
        w->setColor(Color::BLACK);
        x->getParent()->setColor(Color::RED);
        leftRotate(x->getParent());
        w = x->getParent()->getRight();
      }

      bool leftBlack = (w->getLeft() == nullptr) ||
                       (w->getLeft()->getColor() == Color::BLACK);
      bool rightBlack = (w->getRight() == nullptr) ||
                        (w->getRight()->getColor() == Color::BLACK);

      if (leftBlack && rightBlack) {
        w->setColor(Color::RED);
        x = x->getParent();
      } else {
        if (w->getRight() == nullptr ||
            w->getRight()->getColor() == Color::BLACK) {
          if (w->getLeft() != nullptr) {
            w->getLeft()->setColor(Color::BLACK);
          }
          w->setColor(Color::RED);
          rightRotate(w);
          w = x->getParent()->getRight();
        }

        w->setColor(x->getParent()->getColor());
        x->getParent()->setColor(Color::BLACK);
        if (w->getRight() != nullptr) {
          w->getRight()->setColor(Color::BLACK);
        }
        leftRotate(x->getParent());
        x = root;
      }
    } else {
      RBNode *w = x->getParent()->getLeft();

      if (w->getColor() == Color::RED) {
        w->setColor(Color::BLACK);
        x->getParent()->setColor(Color::RED);
        rightRotate(x->getParent());
        w = x->getParent()->getLeft();
      }

      bool leftBlack = (w->getLeft() == nullptr) ||
                       (w->getLeft()->getColor() == Color::BLACK);
      bool rightBlack = (w->getRight() == nullptr) ||
                        (w->getRight()->getColor() == Color::BLACK);

      if (leftBlack && rightBlack) {
        w->setColor(Color::RED);
        x = x->getParent();
      } else {
        if (w->getLeft() == nullptr ||
            w->getLeft()->getColor() == Color::BLACK) {
          if (w->getRight() != nullptr) {
            w->getRight()->setColor(Color::BLACK);
          }
          w->setColor(Color::RED);
          leftRotate(w);
          w = x->getParent()->getLeft();
        }

        w->setColor(x->getParent()->getColor());
        x->getParent()->setColor(Color::BLACK);
        if (w->getLeft() != nullptr) {
          w->getLeft()->setColor(Color::BLACK);
        }
        rightRotate(x->getParent());
        x = root;
      }
    }
  }

  if (x != nullptr) {
    x->setColor(Color::BLACK);
  }

  if (x != nullptr && x != root) {
    x->setColor(Color::BLACK);
  } else if (root != nullptr) {
    root->setColor(Color::BLACK);
  }
}

void RBTree::transplant(const RBNode *u, RBNode *v) {
  if (u->getParent() == nullptr) {
    root = v;
  } else if (u == u->getParent()->getLeft()) {
    u->getParent()->setLeft(v);
  } else {
    u->getParent()->setRight(v);
  }

  if (v != nullptr) {
    v->setParent(u->getParent());
  }
}

bool RBTree::remove(int value) {
  RBNode *z = find(value);
  if (z == nullptr)
    return false;

  RBNode *y = z;
  RBNode *x = nullptr;
  Color y_original_color = y->getColor();

  if (z->getLeft() == nullptr) {
    x = z->getRight();
    if (x == nullptr) {
      x = new RBNode(-1, Color::BLACK, z->getParent(), nullptr, nullptr);
    }
    transplant(z, x);
  } else if (z->getRight() == nullptr) {
    x = z->getLeft();
    transplant(z, x);
  } else {
    y = treeMinimum(z->getRight());
    y_original_color = y->getColor();
    x = y->getRight();

    if (x == nullptr) {
      x = new RBNode(-1, Color::BLACK, y, nullptr, nullptr);
    }

    if (y->getParent() != z) {
      transplant(y, x);
      y->setRight(z->getRight());
      y->getRight()->setParent(y);
    } else {
      x->setParent(y);
    }

    transplant(z, y);
    y->setLeft(z->getLeft());
    y->getLeft()->setParent(y);
    y->setColor(z->getColor());
  }

  delete z;

  if (y_original_color == Color::BLACK) {
    deleteFix(x);
  }

  if (x->getData() == -1) {
    if (x->getParent() != nullptr) {
      if (x->getParent()->getLeft() == x)
        x->getParent()->setLeft(nullptr);
      else if (x->getParent()->getRight() == x)
        x->getParent()->setRight(nullptr);
    }
    delete x;
  }

  return true;
}

void RBTree::deleteTree(RBNode *node) {
  if (node == nullptr)
    return;
  deleteTree(node->getLeft());
  deleteTree(node->getRight());
  delete node;
}

string RBTree::printTree(const RBNode *node, int space, int gap) const {
  stringstream ss;
  if (node == nullptr) {
    return "";
  }

  ss << printTree(node->getRight(), space + gap, gap);

  for (int i = 0; i < space; i++) {
    ss << " ";
  }
  ss << node->getData() << "(";
  if (node->getColor() == Color::RED) {
    ss << "R";
  } else {
    ss << "B";
  }
  ss << ")\n";

  ss << printTree(node->getLeft(), space + gap, gap);
  return ss.str();
}

string RBTree::preOrder(const RBNode *node) const {
  stringstream ss;
  if (node == nullptr)
    return "";
  ss << node->getData() << " ";
  ss << preOrder(node->getLeft());
  ss << preOrder(node->getRight());
  return ss.str();
}

string RBTree::inOrder(const RBNode *node) const {
  stringstream ss;
  if (node == nullptr)
    return "";
  ss << inOrder(node->getLeft());
  ss << node->getData() << " ";
  ss << inOrder(node->getRight());
  return ss.str();
}

string RBTree::postOrder(const RBNode *node) const {
  stringstream ss;
  if (node == nullptr)
    return "";
  ss << postOrder(node->getLeft());
  ss << postOrder(node->getRight());
  ss << node->getData() << " ";
  return ss.str();
}

string RBTree::inWidth(const RBNode *node, bool isRoot) const {
  stringstream ss;
  if (node == nullptr)
    return "";
  if (isRoot)
    ss << node->getData() << " ";
  if (node->getLeft() != nullptr)
    ss << node->getLeft()->getData() << " ";
  if (node->getRight() != nullptr)
    ss << node->getRight()->getData() << " ";
  ss << inWidth(node->getLeft(), false);
  ss << inWidth(node->getRight(), false);
  return ss.str();
}

string RBTree::print() const {
  stringstream ss;
  if (root == nullptr) {
    ss << "Дерево пустое";
    return ss.str();
  }
  ss << "Структура дерева:\n";
  ss << printTree(root, 0, 5);
  ss << "Обход pre-order: " << preOrder(root) << "\n";
  ss << "Обход in-order: " << inOrder(root) << "\n";
  ss << "Обход post-order: " << postOrder(root) << "\n";
  ss << "Обход в ширину: " << inWidth(root, true);
  return ss.str();
}