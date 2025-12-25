/*
g++ -std=c++11 -fprofile-arcs -ftest-coverage -g test.cpp Array.cpp FList.cpp
LList.cpp Queue.cpp Steck.cpp Tree.cpp hashTableChain.cpp hashTableFree.cpp -o
test     -lboost_unit_test_framework -lboost_timer -lboost_system
./test --log_level=message
lcov --capture --directory . --output-file coverage.info --ignore-errors
mismatch,gcov,source lcov --remove coverage.info '/usr/*' '* /boost/ *'
--output-file coverage.filtered.info genhtml coverage.filtered.info
--output-directory coverage_report --ignore-errors unused
*/
#define BOOST_TEST_MODULE AllDataStructuresTests
#define BOOST_TEST_DYN_LINK

#include "Array.h"
#include "FList.h"
#include "LList.h"
#include "Queue.h"
#include "Steck.h"
#include "Tree.h"
#include "hashTableChain.h"
#include "hashTableFree.h"
#include <boost/test/unit_test.hpp>
#include <boost/timer/timer.hpp>
#include <chrono>
#include <fstream>
#include <iomanip>
#include <memory>
#include <random>
#include <set>
#include <sstream>
#include <stdexcept>
#include <string>
#include <vector>
using namespace std;
// Вспомогательные функции для генерации случайных данных
class TestDataGenerator {
private:
  random_device rd;
  mt19937 gen;
  uniform_int_distribution<int> int_dist;
  uniform_real_distribution<double> real_dist;

public:
  TestDataGenerator() : gen(rd()), int_dist(1, 1000), real_dist(0.0, 1.0) {}

  string randomString(size_t length = 10) {
    static const char alphanum[] = "0123456789"
                                   "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
                                   "abcdefghijklmnopqrstuvwxyz";

    string result;
    result.reserve(length);

    for (size_t i = 0; i < length; ++i) {
      result += alphanum[int_dist(gen) % (sizeof(alphanum) - 1)];
    }

    return result;
  }

  int randomInt(int min = 1, int max = 1000) {
    uniform_int_distribution<int> dist(min, max);
    return dist(gen);
  }

  double randomDouble(double min = 0.0, double max = 1.0) {
    uniform_real_distribution<double> dist(min, max);
    return dist(gen);
  }

  bool randomBool() { return int_dist(gen) % 2 == 0; }

  vector<string> randomStringVector(size_t count, size_t strLength = 5) {
    vector<string> result;
    for (size_t i = 0; i < count; ++i) {
      result.push_back(randomString(strLength));
    }
    return result;
  }
};

// Глобальный генератор тестовых данных
TestDataGenerator testDataGen;

// Перенаправление вывода для тестирования методов print
string captureOutput(function<void()> func) {
  stringstream buffer;
  streambuf *old = cout.rdbuf(buffer.rdbuf());
  func();
  cout.rdbuf(old);
  return buffer.str();
}

// Вспомогательная функция для проверки дерева без сравнения Color
bool treeContains(RBTree &tree, int value) {
  return tree.find(value) != nullptr;
}

// ==================== ARRAY TESTS ====================

BOOST_AUTO_TEST_SUITE(ArrayTestSuite)

BOOST_AUTO_TEST_CASE(TestArrayBasicOperations) {
  Array arr;

  // Проверяем начальное состояние
  BOOST_CHECK(arr.getSize() == 0);
  BOOST_CHECK(arr.getData() == nullptr);

  // Добавление элементов
  arr.pushEnd("first");
  BOOST_CHECK(arr.getSize() == 1);
  BOOST_CHECK(arr.get(0) == "first");

  arr.pushEnd("second");
  BOOST_CHECK(arr.getSize() == 2);
  BOOST_CHECK(arr.get(1) == "second");

  // Добавление по индексу
  arr.push("middle", 1);
  BOOST_CHECK(arr.getSize() == 3);
  BOOST_CHECK(arr.get(1) == "middle");

  // Удаление
  arr.remove(1);
  BOOST_CHECK(arr.getSize() == 2);
  BOOST_CHECK(arr.get(1) == "second");

  // Замена
  arr.swap("modified", 0);
  BOOST_CHECK(arr.get(0) == "modified");
}

BOOST_AUTO_TEST_CASE(TestArrayCopyAndAssignment) {
  Array arr1;
  arr1.pushEnd("A");
  arr1.pushEnd("B");
  arr1.pushEnd("C");

  // Конструктор копирования
  Array arr2(arr1);
  BOOST_CHECK(arr2.getSize() == 3);
  BOOST_CHECK(arr2.get(0) == "A");
  BOOST_CHECK(arr2.get(1) == "B");
  BOOST_CHECK(arr2.get(2) == "C");

  // Оператор присваивания
  Array arr3;
  arr3 = arr1;
  BOOST_CHECK(arr3.getSize() == 3);
  BOOST_CHECK(arr3.get(0) == "A");

  // Самоприсваивание
  arr3 = arr3;
  BOOST_CHECK(arr3.getSize() == 3);

  // Проверка очистки при присваивании
  Array arr4;
  arr4.pushEnd("X");
  arr4.pushEnd("Y");
  arr4 = arr1;
  BOOST_CHECK(arr4.getSize() == 3);
  BOOST_CHECK(arr4.get(0) == "A");
}

BOOST_AUTO_TEST_CASE(TestArraySetMethods) {
  Array arr;

  // Тестируем setSize и setData
  arr.setSize(5);
  BOOST_CHECK(arr.getSize() == 5);

  string *newData = new string[3];
  newData[0] = "a";
  newData[1] = "b";
  newData[2] = "c";

  arr.setData(newData);
  BOOST_CHECK(arr.getData() == newData);
}

BOOST_AUTO_TEST_CASE(TestArrayPushWithNullData) {
  Array arr;

  // Создаем пустой массив
  arr.setData(nullptr);
  arr.setSize(0);

  // push с нулевым data должен работать корректно
  arr.push("test", 0);
  BOOST_CHECK(arr.getSize() == 1);
  BOOST_CHECK(arr.get(0) == "test");

  Array arr2;
  arr2.push("test2", 5); // Индекс вне диапазона
  BOOST_CHECK(arr2.getSize() == 1);
  BOOST_CHECK(arr2.get(0) == "test2");
}

BOOST_AUTO_TEST_CASE(TestArrayRemoveBoundary) {
  Array arr;

  // Удаление из пустого массива
  bool result = arr.remove(0);
  BOOST_CHECK(!result);

  // Создаем массив с одним элементом
  arr.pushEnd("single");
  BOOST_CHECK(arr.getSize() == 1);

  // Удаляем единственный элемент
  BOOST_CHECK(arr.remove(0));
  BOOST_CHECK(arr.getSize() == 0);

  // Еще раз попытка удаления
  result = arr.remove(0);
  BOOST_CHECK(!result);

  // Индекс вне массива
  arr.pushEnd("a");
  arr.pushEnd("b");
  result = arr.remove(5);
  BOOST_CHECK(!result);
  BOOST_CHECK(arr.getSize() == 2);
}

BOOST_AUTO_TEST_CASE(TestArraySwapBoundary) {
  Array arr;

  // Замена в пустом массиве
  bool result = arr.swap("new", 0);
  BOOST_CHECK(!result);

  // Замена с индексом вне массива
  arr.pushEnd("a");
  result = arr.swap("new", 5);
  BOOST_CHECK(!result);
  BOOST_CHECK(arr.get(0) == "a");
}

BOOST_AUTO_TEST_CASE(TestArrayGetBoundary) {
  Array arr;

  // Получение из пустого массива
  string result = arr.get(0);
  BOOST_CHECK(result.empty());

  // Индекс вне массива
  arr.pushEnd("test");
  result = arr.get(5);
  BOOST_CHECK(result.empty());
}

BOOST_AUTO_TEST_CASE(TestArrayPrintBoundary) {
  Array arr;

  // Печать пустого массива
  string output = captureOutput([&arr]() { arr.print(); });
  BOOST_CHECK(output.find("Массив пуст") != string::npos);
}

BOOST_AUTO_TEST_CASE(TestArrayRandomOperations) {
  Array arr;
  const int OPERATIONS = 100;

  for (int i = 0; i < OPERATIONS; ++i) {
    int operation = testDataGen.randomInt(0, 3);

    if (operation == 0 || arr.getSize() == 0) {
      // pushEnd
      string val = testDataGen.randomString(5);
      arr.pushEnd(val);
      BOOST_CHECK(arr.get(arr.getSize() - 1) == val);
    } else if (operation == 1) {
      // push
      int index = testDataGen.randomInt(0, arr.getSize() - 1);
      string val = testDataGen.randomString(5);
      size_t oldSize = arr.getSize();
      arr.push(val, index);
      BOOST_CHECK(arr.getSize() == oldSize + 1);
      BOOST_CHECK(arr.get(index) == val);
    } else if (operation == 2) {
      // remove
      int index = testDataGen.randomInt(0, arr.getSize() - 1);
      size_t oldSize = arr.getSize();
      arr.remove(index);
      BOOST_CHECK(arr.getSize() == oldSize - 1);
    } else {
      // swap
      int index = testDataGen.randomInt(0, arr.getSize() - 1);
      string val = testDataGen.randomString(5);
      arr.swap(val, index);
      BOOST_CHECK(arr.get(index) == val);
    }
  }
}

BOOST_AUTO_TEST_CASE(TestArrayPrint) {
  Array arr;
  arr.pushEnd("test1");
  arr.pushEnd("test2");
  arr.pushEnd("test3");

  string output = captureOutput([&arr]() { arr.print(); });
  BOOST_CHECK(!output.empty());
  BOOST_CHECK(output.find("test1") != string::npos);
  BOOST_CHECK(output.find("test2") != string::npos);
  BOOST_CHECK(output.find("test3") != string::npos);
}

BOOST_AUTO_TEST_SUITE_END()

// ==================== FLIST TESTS ====================

BOOST_AUTO_TEST_SUITE(FListTestSuite)

BOOST_AUTO_TEST_CASE(TestFListBasicOperations) {
  FList list;
  BOOST_CHECK(list.create("first"));

  BOOST_CHECK(list.getHead() != nullptr);
  BOOST_CHECK(list.getHead()->getData() == "first");

  BOOST_CHECK(list.addTail("second"));
  BOOST_CHECK(list.addTail("third"));

  // Проверка поиска
  FLNode *node = list.getByIndex(1);
  BOOST_CHECK(node != nullptr);
  BOOST_CHECK(node->getData() == "second");

  node = list.getByData("third");
  BOOST_CHECK(node != nullptr);
  BOOST_CHECK(node->getData() == "third");

  // Удаление
  BOOST_CHECK(list.deleteHead());
  BOOST_CHECK(list.getHead()->getData() == "second");

  BOOST_CHECK(list.deleteTail());
  BOOST_CHECK(list.getHead()->getData() == "second");
}

BOOST_AUTO_TEST_CASE(TestFListNodeSetData) {
  FLNode node("original", nullptr);
  BOOST_CHECK(node.getData() == "original");

  node.setData("modified");
  BOOST_CHECK(node.getData() == "modified");
}

BOOST_AUTO_TEST_CASE(TestFListCopyAndAssignment) {
  FList list1;
  BOOST_CHECK(list1.create("A"));
  BOOST_CHECK(list1.addTail("B"));
  BOOST_CHECK(list1.addTail("C"));

  // Конструктор копирования
  FList list2(list1);

  BOOST_CHECK(list2.getHead() != nullptr);
  BOOST_CHECK(list2.getHead()->getData() == "A");

  // Проверка по индексу
  FLNode *node = list2.getByIndex(1);
  BOOST_CHECK(node != nullptr);
  BOOST_CHECK(node->getData() == "B");

  // Оператор присваивания с непустым левым операндом
  FList list3;
  BOOST_CHECK(list3.create("X"));
  BOOST_CHECK(list3.addTail("Y"));
  BOOST_CHECK(list3.addTail("Z"));

  list3 = list1; // Теперь list3 должен содержать A, B, C
  BOOST_CHECK(list3.getHead() != nullptr);
  BOOST_CHECK(list3.getHead()->getData() == "A");

  // Проверка очистки при присваивании
  FLNode *thirdNode = list3.getByIndex(2);
  BOOST_CHECK(thirdNode != nullptr);
  BOOST_CHECK(thirdNode->getData() == "C");

  // Самоприсваивание
  list3 = list3;
  BOOST_CHECK(list3.getHead() != nullptr);
  BOOST_CHECK(list3.getHead()->getData() == "A");
}

BOOST_AUTO_TEST_CASE(TestFListConstGetParent) {
  FList list;
  BOOST_CHECK(list.create("A"));
  BOOST_CHECK(list.addTail("B"));
  BOOST_CHECK(list.addTail("C"));

  // Получаем const указатель на узел B
  const FLNode *nodeB = list.getByData("B");
  BOOST_REQUIRE(nodeB != nullptr);

  // Тестируем константную версию getParent через const ссылку на список
  const FList &constList = list;
  const FLNode *parentOfB = constList.getParent(nodeB);

  BOOST_CHECK(parentOfB != nullptr);
  BOOST_CHECK(parentOfB->getData() == "A");

  // Тест для головы
  const FLNode *nodeA = list.getByData("A");
  BOOST_REQUIRE(nodeA != nullptr);
  const FLNode *parentOfA = constList.getParent(nodeA);
  BOOST_CHECK(parentOfA == list.getHead()); // Для головы должен вернуть head

  // Тест для несуществующего узла
  auto nonExistentNode = reinterpret_cast<const FLNode *>(0x1234);
  const FLNode *parentOfNonExistent = constList.getParent(nonExistentNode);
  BOOST_CHECK(parentOfNonExistent == nullptr);

  // Тест пустого списка
  FList emptyList;
  const FList &constEmptyList = emptyList;
  const FLNode *parentInEmpty = constEmptyList.getParent(nodeA);
  BOOST_CHECK(parentInEmpty == nullptr);
}

BOOST_AUTO_TEST_CASE(TestFListAddBeforeComplex) {
  FList list;

  // Создаем список: A -> B -> C -> D
  BOOST_CHECK(list.create("A"));
  BOOST_CHECK(list.addTail("B"));
  BOOST_CHECK(list.addTail("C"));
  BOOST_CHECK(list.addTail("D"));

  // Добавляем перед B (должен стать A -> X -> B -> C -> D)
  FLNode *nodeB = list.getByData("B");
  BOOST_REQUIRE(nodeB != nullptr);
  BOOST_CHECK(list.addBefore(nodeB, "X"));

  // Проверяем структуру
  BOOST_CHECK(list.getHead()->getData() == "A"); // Голова осталась A
  BOOST_CHECK(list.getHead()->getNext()->getData() == "X"); // После A идет X
  BOOST_CHECK(list.getHead()->getNext()->getNext()->getData() == "B");
  BOOST_CHECK(list.getHead()->getNext()->getNext()->getNext()->getData() ==
              "C");
  BOOST_CHECK(
      list.getHead()->getNext()->getNext()->getNext()->getNext()->getData() ==
      "D");

  // Добавляем перед D (в середине, теперь список: A -> X -> B -> C -> Y -> D)
  FLNode *nodeD = list.getByData("D");
  BOOST_REQUIRE(nodeD != nullptr);
  BOOST_CHECK(list.addBefore(nodeD, "Y"));

  // Проверяем, что Y добавился перед D
  FLNode *nodeC = list.getByData("C");
  BOOST_REQUIRE(nodeC != nullptr);
  BOOST_CHECK(nodeC->getNext()->getData() == "Y");
  BOOST_CHECK(nodeC->getNext()->getNext()->getData() == "D");

  // Пытаемся добавить перед несуществующим узлом
  BOOST_CHECK(!list.addBefore(nullptr, "Z"));

  // Добавляем перед головой A (теперь W -> A -> X -> B -> C -> Y -> D)
  FLNode *headNode = list.getHead();
  BOOST_REQUIRE(headNode != nullptr);
  BOOST_CHECK(list.addBefore(headNode, "W"));
  BOOST_CHECK(list.getHead()->getData() == "W");
  BOOST_CHECK(list.getHead()->getNext()->getData() == "A");
}

BOOST_AUTO_TEST_CASE(TestFListAddBeforeEdgeCases) {
  // Тест с одним элементом
  FList singleList;
  BOOST_CHECK(singleList.create("A"));

  FLNode *nodeA = singleList.getByData("A");
  BOOST_REQUIRE(nodeA != nullptr);

  // Добавляем перед единственным элементом (должен вызвать addHead)
  BOOST_CHECK(singleList.addBefore(nodeA, "B"));
  BOOST_CHECK(singleList.getHead()->getData() == "B");
  BOOST_CHECK(singleList.getHead()->getNext()->getData() == "A");
  BOOST_CHECK(singleList.getHead()->getNext()->getNext() == nullptr);

  // Тест, когда getParent возвращает nullptr
  FList list2;
  BOOST_CHECK(list2.create("X"));
  BOOST_CHECK(list2.addTail("Y"));

  // Создаем "чужой" узел и пытаемся добавить перед ним
  FLNode *foreignNode = new FLNode("foreign", nullptr);
  BOOST_CHECK(!list2.addBefore(foreignNode, "Z"));
  delete foreignNode;

  // Тест добавления в середину длинного списка
  FList longList;
  BOOST_CHECK(longList.create("1"));
  for (int i = 2; i <= 10; ++i) {
    BOOST_CHECK(longList.addTail(to_string(i)));
  }

  // Добавляем перед "5" (должен стать ... "4" -> "4.5" -> "5" ...)
  FLNode *node5 = longList.getByData("5");
  BOOST_REQUIRE(node5 != nullptr);
  BOOST_CHECK(longList.addBefore(node5, "4.5"));

  // Проверяем, что 4.5 на месте
  FLNode *node4 = longList.getByData("4");
  BOOST_REQUIRE(node4 != nullptr);
  BOOST_CHECK(node4->getNext()->getData() == "4.5");
  BOOST_CHECK(node4->getNext()->getNext()->getData() == "5");

  // Проверяем общую структуру
  FLNode *current = longList.getHead();
  vector<string> expected = {"1", "2", "3", "4", "4.5", "5",
                             "6", "7", "8", "9", "10"};
  for (size_t i = 0; i < expected.size(); ++i) {
    BOOST_REQUIRE(current != nullptr);
    BOOST_CHECK(current->getData() == expected[i]);
    current = current->getNext();
  }
  BOOST_CHECK(current == nullptr);
}

BOOST_AUTO_TEST_CASE(TestFListBothGetParentVersions) {
  FList list;
  BOOST_CHECK(list.create("A"));
  BOOST_CHECK(list.addTail("B"));
  BOOST_CHECK(list.addTail("C"));

  // Тест не-const версии
  FLNode *nodeB = list.getByData("B");
  FLNode *nodeC = list.getByData("C");

  BOOST_REQUIRE(nodeB != nullptr);
  BOOST_REQUIRE(nodeC != nullptr);

  FLNode *parentOfB = list.getParent(nodeB);
  FLNode *parentOfC = list.getParent(nodeC);

  BOOST_CHECK(parentOfB != nullptr);
  BOOST_CHECK(parentOfB->getData() == "A");

  BOOST_CHECK(parentOfC != nullptr);
  BOOST_CHECK(parentOfC->getData() == "B");

  // Проверяем родителя головы
  FLNode *nodeA = list.getByData("A");
  BOOST_REQUIRE(nodeA != nullptr);
  FLNode *parentOfA = list.getParent(nodeA);
  BOOST_CHECK(parentOfA ==
              list.getHead()); // Для головы getParent возвращает head

  // Тест, что можем модифицировать через не-const parent
  if (parentOfC != nullptr) {
    // Запоминаем оригинальный узел C
    FLNode *originalC = parentOfC->getNext();
    BOOST_REQUIRE(originalC != nullptr);
    BOOST_CHECK(originalC->getData() == "C");

    // Создаем новый узел
    FLNode *newNode = new FLNode("C_modified", originalC->getNext());

    // Модифицируем через parent
    parentOfC->setNext(newNode);

    // Проверяем, что изменение применилось
    BOOST_CHECK(parentOfC->getNext()->getData() == "C_modified");

    // Восстанавливаем оригинальную структуру
    delete newNode;
    parentOfC->setNext(originalC);
  }

  // Тест const версии
  const FList &constList = list;
  const FLNode *constNodeB = list.getByData("B");
  const FLNode *constParentOfB = constList.getParent(constNodeB);

  BOOST_CHECK(constParentOfB != nullptr);
  BOOST_CHECK(constParentOfB->getData() == "A");

  // Проверяем const версию для несуществующего узла
  auto nonExistentNode = reinterpret_cast<const FLNode *>(0x1234);
  const FLNode *parentOfNonExistent = constList.getParent(nonExistentNode);
  BOOST_CHECK(parentOfNonExistent == nullptr);
}

BOOST_AUTO_TEST_CASE(TestFListSetHead) {
  FList list;
  BOOST_CHECK(list.create("original"));

  FLNode *newHead = new FLNode("new_head", nullptr);
  list.setHead(newHead);

  BOOST_CHECK(list.getHead() == newHead);
  BOOST_CHECK(list.getHead()->getData() == "new_head");

  list.setHead(nullptr);
  delete newHead;
}

BOOST_AUTO_TEST_CASE(TestFListGetByDataNotFound) {
  FList list;
  BOOST_CHECK(list.create("A"));
  BOOST_CHECK(list.addTail("B"));

  FLNode *node = list.getByData("nonexistent");
  BOOST_CHECK(node == nullptr);

  // Пустой список
  FList emptyList;
  node = emptyList.getByData("anything");
  BOOST_CHECK(node == nullptr);
}

BOOST_AUTO_TEST_CASE(TestFListAddBeforeHead) {
  FList list;
  BOOST_CHECK(list.create("B"));

  FLNode *headNode = list.getHead();
  BOOST_CHECK(list.addBefore(headNode, "A"));

  BOOST_CHECK(list.getHead()->getData() == "A");
  BOOST_CHECK(list.getHead()->getNext()->getData() == "B");
}

BOOST_AUTO_TEST_CASE(TestFListDeleteBeforeEdgeCases) {
  FList list;
  BOOST_CHECK(list.create("A"));
  BOOST_CHECK(list.addTail("B"));
  BOOST_CHECK(list.addTail("C"));

  // Попытка удалить перед первым элементом
  FLNode *firstNode = list.getHead();
  BOOST_CHECK(!list.deleteBefore(firstNode));
  BOOST_CHECK(list.getHead()->getData() == "A");

  // Удалить перед вторым элементом (удалится первый)
  FLNode *secondNode = list.getByIndex(1);
  BOOST_CHECK(list.deleteBefore(secondNode));
  BOOST_CHECK(list.getHead()->getData() == "B");
  BOOST_CHECK(list.getHead()->getNext()->getData() == "C");

  // Создаем новый список для другого теста
  FList list2;
  BOOST_CHECK(list2.create("X"));
  BOOST_CHECK(list2.addTail("Y"));
  BOOST_CHECK(list2.addTail("Z"));

  // Удалить перед последним
  FLNode *lastNode = list2.getByIndex(2);
  BOOST_CHECK(list2.deleteBefore(lastNode));
  BOOST_CHECK(list2.getHead()->getData() == "X");
  BOOST_CHECK(list2.getHead()->getNext()->getData() == "Z");
}

BOOST_AUTO_TEST_CASE(TestFListDeleteDataEmptyList) {
  FList list;

  BOOST_CHECK(!list.deleteData("anything"));
}

BOOST_AUTO_TEST_CASE(TestFListRandomOperations) {
  FList list;
  const int OPERATIONS = 50;

  // Создаем начальный список
  BOOST_CHECK(list.create(testDataGen.randomString(5)));

  for (int i = 0; i < OPERATIONS; ++i) {
    int operation = testDataGen.randomInt(0, 7);

    if (operation == 0) {
      // addTail
      string val = testDataGen.randomString(5);
      list.addTail(val);
    } else if (operation == 1) {
      // addHead
      string val = testDataGen.randomString(5);
      list.addHead(val);
    } else if (operation == 2 && list.getHead() != nullptr) {
      // addAfter
      int index = testDataGen.randomInt(0, 5);
      FLNode *node = list.getByIndex(index);
      if (node != nullptr) {
        string val = testDataGen.randomString(5);
        list.addAfter(node, val);
      }
    } else if (operation == 3 && list.getHead() != nullptr) {
      // addBefore
      int index = testDataGen.randomInt(0, 5);
      FLNode *node = list.getByIndex(index);
      if (node != nullptr) {
        string val = testDataGen.randomString(5);
        list.addBefore(node, val);
      }
    } else if (operation == 4) {
      // deleteTail
      list.deleteTail();
    } else if (operation == 5) {
      // deleteHead
      list.deleteHead();
    } else if (operation == 6 && list.getHead() != nullptr) {
      // deleteData
      // Получаем случайный элемент из списка
      FLNode *current = list.getHead();
      int steps = testDataGen.randomInt(0, 3);
      while (steps-- > 0 && current->getNext() != nullptr) {
        current = current->getNext();
      }
      if (current != nullptr) {
        list.deleteData(current->getData());
      }
    }
  }

  BOOST_CHECK(true); // Если не упало - тест пройден
}

BOOST_AUTO_TEST_CASE(TestFListGetParent) {
  FList list;
  BOOST_CHECK(list.create("A"));
  BOOST_CHECK(list.addTail("B"));
  BOOST_CHECK(list.addTail("C"));

  FLNode *nodeC = list.getByData("C");
  FLNode *parent = list.getParent(nodeC);
  BOOST_CHECK(parent != nullptr);
  BOOST_CHECK(parent->getData() == "B");

  FLNode *nodeA = list.getByData("A");
  parent = list.getParent(nodeA);
  BOOST_CHECK(parent == list.getHead()); // Для головы getParent возвращает head
}

BOOST_AUTO_TEST_CASE(TestFListDeleteBeforeAfter) {
  FList list;
  BOOST_CHECK(list.create("A"));
  BOOST_CHECK(list.addTail("B"));
  BOOST_CHECK(list.addTail("C"));
  BOOST_CHECK(list.addTail("D"));

  FLNode *nodeB = list.getByData("B");
  BOOST_REQUIRE(nodeB != nullptr);

  // Удаляем после B (должен удалиться C)
  BOOST_CHECK(list.deleteAfter(nodeB));
  FLNode *nodeAfterB = nodeB->getNext();
  BOOST_CHECK(nodeAfterB != nullptr);
  BOOST_CHECK(nodeAfterB->getData() == "D");

  // Удаляем до D (должен удалиться B)
  FLNode *nodeD = list.getByData("D");
  BOOST_REQUIRE(nodeD != nullptr);
  BOOST_CHECK(list.deleteBefore(nodeD));
  FLNode *nodeBeforeD = list.getParent(nodeD);
  BOOST_CHECK(nodeBeforeD != nullptr);
  BOOST_CHECK(nodeBeforeD->getData() == "A");
}


BOOST_AUTO_TEST_CASE(TestFListPrint) {
  FList list;
  BOOST_CHECK(list.create("test1"));
  BOOST_CHECK(list.addTail("test2"));
  BOOST_CHECK(list.addTail("test3"));

  string output = captureOutput([&list]() { list.print(); });
  BOOST_CHECK(!output.empty());
  BOOST_CHECK(output.find("test1") != string::npos);
  BOOST_CHECK(output.find("test2") != string::npos);
  BOOST_CHECK(output.find("test3") != string::npos);
}

BOOST_AUTO_TEST_SUITE_END()

// ==================== LLIST TESTS ====================

BOOST_AUTO_TEST_SUITE(LListTestSuite)

BOOST_AUTO_TEST_CASE(TestLListBasicOperations) {
  LList list;
  BOOST_CHECK(list.create("first"));

  BOOST_CHECK(list.getHead() != nullptr);
  BOOST_CHECK(list.getTail() != nullptr);
  BOOST_CHECK(list.getHead()->getData() == "first");

  BOOST_CHECK(list.addTail("second"));
  BOOST_CHECK(list.addTail("third"));

  BOOST_CHECK(list.getTail()->getData() == "third");
  BOOST_CHECK(list.getHead()->getNext()->getData() == "second");

  // Удаление
  BOOST_CHECK(list.deleteHead());
  BOOST_CHECK(list.getHead()->getData() == "second");

  BOOST_CHECK(list.deleteTail());
  BOOST_CHECK(list.getTail()->getData() == "second");
}

BOOST_AUTO_TEST_CASE(TestLListDeleteAfter) {
  LList list;
  BOOST_CHECK(list.create("A"));
  BOOST_CHECK(list.addTail("B"));
  BOOST_CHECK(list.addTail("C"));
  BOOST_CHECK(list.addTail("D"));

  // Удаляем элемент после первого (должен удалиться B)
  LLNode *firstNode = list.getHead();
  BOOST_CHECK(list.deleteAfter(firstNode));

  BOOST_CHECK(list.getHead()->getData() == "A");
  BOOST_CHECK(list.getHead()->getNext()->getData() == "C");
  BOOST_CHECK(list.getTail()->getData() == "D");

  // Удаляем элемент после последнего (ничего не должно удалиться)
  LLNode *lastNode = list.getTail();
  BOOST_CHECK(!list.deleteAfter(lastNode)); // Не должно ничего сделать
  BOOST_CHECK(list.getTail()->getData() == "D");

  // Удаляем элемент перед хвостом (должен удалиться C)
  LLNode *secondNode = list.getByIndex(1);
  BOOST_CHECK(
      list.deleteAfter(secondNode)); // Удаляем после C, должен удалиться D

  BOOST_CHECK(list.getHead()->getData() == "A");
  BOOST_CHECK(list.getHead()->getNext()->getData() == "C");
  BOOST_CHECK(list.getTail()->getData() == "C");

  // Создаем новый список для теста удаления после предпоследнего
  LList list2;
  BOOST_CHECK(list2.create("X"));
  BOOST_CHECK(list2.addTail("Y"));
  BOOST_CHECK(list2.addTail("Z"));

  // Удаляем после первого (удалится Y)
  LLNode *firstNode2 = list2.getHead();
  BOOST_CHECK(list2.deleteAfter(firstNode2));

  BOOST_CHECK(list2.getHead()->getData() == "X");
  BOOST_CHECK(list2.getHead()->getNext()->getData() == "Z");
  BOOST_CHECK(list2.getTail()->getData() == "Z");
}

BOOST_AUTO_TEST_CASE(TestLListDeleteAfterTail) {
  LList list;
  BOOST_CHECK(list.create("A"));
  BOOST_CHECK(list.addTail("B"));

  // Удаляем после предпоследнего (должен удалиться B через deleteTail)
  LLNode *firstNode = list.getHead();
  BOOST_CHECK(list.deleteAfter(firstNode)); // Должен вызвать deleteTail()

  BOOST_CHECK(list.getHead()->getData() == "A");
  BOOST_CHECK(list.getTail()->getData() == "A");
  BOOST_CHECK(list.getHead()->getNext() == nullptr);
}

BOOST_AUTO_TEST_CASE(TestLListNodeSetData) {
  LLNode node("original", nullptr, nullptr);
  BOOST_CHECK(node.getData() == "original");

  node.setData("modified");
  BOOST_CHECK(node.getData() == "modified");
}

BOOST_AUTO_TEST_CASE(TestLListCopyAndAssignment) {
  LList list1;
  BOOST_CHECK(list1.create("A"));
  BOOST_CHECK(list1.addTail("B"));
  BOOST_CHECK(list1.addTail("C"));

  // Конструктор копирования
  LList list2(list1);

  BOOST_CHECK(list2.getHead() != nullptr);
  BOOST_CHECK(list2.getHead()->getData() == "A");
  BOOST_CHECK(list2.getTail()->getData() == "C");

  // Оператор присваивания с непустым левым операндом
  LList list3;
  BOOST_CHECK(list3.create("X"));
  BOOST_CHECK(list3.addTail("Y"));
  BOOST_CHECK(list3.addTail("Z"));

  list3 = list1; // Теперь list3 должен содержать A, B, C
  BOOST_CHECK(list3.getHead() != nullptr);
  BOOST_CHECK(list3.getHead()->getData() == "A");
  BOOST_CHECK(list3.getTail()->getData() == "C");

  // Самоприсваивание
  list3 = list3;
  BOOST_CHECK(list3.getHead() != nullptr);
  BOOST_CHECK(list3.getHead()->getData() == "A");
}

BOOST_AUTO_TEST_CASE(TestLListSetHeadTail) {
  LList list;
  BOOST_CHECK(list.create("original"));

  LLNode *newHead = new LLNode("new_head", nullptr, nullptr);
  LLNode *newTail = new LLNode("new_tail", nullptr, nullptr);

  list.setHead(newHead);
  list.setTail(newTail);

  BOOST_CHECK(list.getHead() == newHead);
  BOOST_CHECK(list.getTail() == newTail);
  BOOST_CHECK(list.getHead()->getData() == "new_head");
  BOOST_CHECK(list.getTail()->getData() == "new_tail");

  list.setHead(nullptr);
  list.setTail(nullptr);
  delete newHead;
  delete newTail;
}

BOOST_AUTO_TEST_CASE(TestLListAddAfterTail) {
  LList list;
  BOOST_CHECK(list.create("A"));

  LLNode *tailNode = list.getTail();
  BOOST_CHECK(list.addAfter(tailNode, "B"));

  BOOST_CHECK(list.getTail()->getData() == "B");
  BOOST_CHECK(list.getHead()->getData() == "A");
  BOOST_CHECK(list.getHead()->getNext()->getData() == "B");
}

BOOST_AUTO_TEST_CASE(TestLListAddBeforeHead) {
  LList list;
  BOOST_CHECK(list.create("B"));

  LLNode *headNode = list.getHead();
  BOOST_CHECK(list.addBefore(headNode, "A"));

  BOOST_CHECK(list.getHead()->getData() == "A");
  BOOST_CHECK(list.getTail()->getData() == "B");
  BOOST_CHECK(list.getHead()->getNext()->getData() == "B");
}

BOOST_AUTO_TEST_CASE(TestLListDeleteBefore) {
  LList list;
  BOOST_CHECK(list.create("A"));
  BOOST_CHECK(list.addTail("B"));
  BOOST_CHECK(list.addTail("C"));
  BOOST_CHECK(list.addTail("D"));

  // Удалить перед последним элементом
  LLNode *lastNode = list.getTail();
  BOOST_CHECK(list.deleteBefore(lastNode)); // Должен удалить C

  BOOST_CHECK(list.getHead()->getData() == "A");
  BOOST_CHECK(list.getHead()->getNext()->getData() == "B");
  BOOST_CHECK(list.getTail()->getData() == "D");

  // Попытка удалить перед первым
  LLNode *firstNode = list.getHead();
  BOOST_CHECK(!list.deleteBefore(firstNode));

  // Удалить перед вторым (удалит первый)
  LLNode *secondNode = list.getByIndex(1);
  BOOST_CHECK(list.deleteBefore(secondNode));
  BOOST_CHECK(list.getHead()->getData() == "B");
  BOOST_CHECK(list.getTail()->getData() == "D");
}

BOOST_AUTO_TEST_CASE(TestLListDeleteDataComplex) {
  LList list;
  BOOST_CHECK(list.create("A"));
  BOOST_CHECK(list.addTail("B"));
  BOOST_CHECK(list.addTail("C"));
  BOOST_CHECK(list.addTail("D"));
  BOOST_CHECK(list.addTail("E"));

  // Удалить средний элемент
  BOOST_CHECK(list.deleteData("C"));
  BOOST_CHECK(list.getByIndex(0)->getData() == "A");
  BOOST_CHECK(list.getByIndex(1)->getData() == "B");
  BOOST_CHECK(list.getByIndex(2)->getData() == "D");
  BOOST_CHECK(list.getByIndex(3)->getData() == "E");

  // Удалить хвост
  BOOST_CHECK(list.deleteData("E"));
  BOOST_CHECK(list.getTail()->getData() == "D");

  // Удалить голову
  BOOST_CHECK(list.deleteData("A"));
  BOOST_CHECK(list.getHead()->getData() == "B");

  // Удалить несуществующий элемент
  BOOST_CHECK(!list.deleteData("nonexistent"));
}

BOOST_AUTO_TEST_CASE(TestLListRandomOperations) {
  LList list;
  const int OPERATIONS = 50;

  // Создаем начальный список
  BOOST_CHECK(list.create(testDataGen.randomString(5)));

  for (int i = 0; i < OPERATIONS; ++i) {
    int operation = testDataGen.randomInt(0, 8);

    if (operation == 0) {
      // addTail
      string val = testDataGen.randomString(5);
      list.addTail(val);
    } else if (operation == 1) {
      // addHead
      string val = testDataGen.randomString(5);
      list.addHead(val);
    } else if (operation == 2 && list.getHead() != nullptr) {
      // addAfter
      int index = testDataGen.randomInt(0, 5);
      LLNode *node = list.getByIndex(index);
      if (node != nullptr) {
        string val = testDataGen.randomString(5);
        list.addAfter(node, val);
      }
    } else if (operation == 3 && list.getHead() != nullptr) {
      // addBefore
      int index = testDataGen.randomInt(0, 5);
      LLNode *node = list.getByIndex(index);
      if (node != nullptr) {
        string val = testDataGen.randomString(5);
        list.addBefore(node, val);
      }
    } else if (operation == 4) {
      // deleteTail
      list.deleteTail();
    } else if (operation == 5) {
      // deleteHead
      list.deleteHead();
    } else if (operation == 6 && list.getHead() != nullptr) {
      // deleteData
      // Получаем случайный элемент из списка
      LLNode *current = list.getHead();
      int steps = testDataGen.randomInt(0, 3);
      while (steps-- > 0 && current->getNext() != nullptr) {
        current = current->getNext();
      }
      if (current != nullptr) {
        list.deleteData(current->getData());
      }
    } else if (operation == 7 && list.getHead() != nullptr) {
      // deleteAfter
      int index = testDataGen.randomInt(0, 3);
      LLNode *node = list.getByIndex(index);
      if (node != nullptr && node->getNext() != nullptr) {
        list.deleteAfter(node);
      }
    } else if (operation == 8 && list.getHead() != nullptr) {
      // deleteBefore
      int index = testDataGen.randomInt(1, 4); // Не первый элемент
      LLNode *node = list.getByIndex(index);
      if (node != nullptr && node->getPrevious() != nullptr) {
        list.deleteBefore(node);
      }
    }
  }

  BOOST_CHECK(true); // Если не упало - тест пройден
}

BOOST_AUTO_TEST_CASE(TestLListGetByData) {
  LList list;
  BOOST_CHECK(list.create("A"));
  BOOST_CHECK(list.addTail("B"));
  BOOST_CHECK(list.addTail("C"));

  LLNode *node = list.getByData("B");
  BOOST_CHECK(node != nullptr);
  BOOST_CHECK(node->getData() == "B");

  node = list.getByData("non_existent");
  BOOST_CHECK(node == nullptr);
}

BOOST_AUTO_TEST_CASE(TestLListPrint) {
  LList list;
  BOOST_CHECK(list.create("test1"));
  BOOST_CHECK(list.addTail("test2"));
  BOOST_CHECK(list.addTail("test3"));

  string output = captureOutput([&list]() { list.print(); });
  BOOST_CHECK(!output.empty());
  BOOST_CHECK(output.find("test1") != string::npos);
  BOOST_CHECK(output.find("test2") != string::npos);
  BOOST_CHECK(output.find("test3") != string::npos);
}

BOOST_AUTO_TEST_SUITE_END()

// ==================== QUEUE TESTS ====================

BOOST_AUTO_TEST_SUITE(QueueTestSuite)

BOOST_AUTO_TEST_CASE(TestQueueBasicOperations) {
  Queue queue;
  BOOST_CHECK(queue.create("first"));

  BOOST_CHECK(queue.getHead() != nullptr);
  BOOST_CHECK(queue.getTail() != nullptr);
  BOOST_CHECK(queue.getHead()->getData() == "first");

  BOOST_CHECK(queue.push("second"));
  BOOST_CHECK(queue.push("third"));

  BOOST_CHECK(queue.getTail()->getData() == "third");
  BOOST_CHECK(queue.getHead()->getNext()->getData() == "second");

  // Извлечение
  BOOST_CHECK(queue.pop());
  BOOST_CHECK(queue.getHead()->getData() == "second");

  BOOST_CHECK(queue.pop());
  BOOST_CHECK(queue.getHead()->getData() == "third");

  BOOST_CHECK(queue.pop());
  BOOST_CHECK(queue.getHead() == nullptr);
  BOOST_CHECK(queue.getTail() == nullptr);
}

BOOST_AUTO_TEST_CASE(TestQueueNodeMethods) {
  QNode node("test", nullptr, nullptr);
  BOOST_CHECK(node.getData() == "test");
  BOOST_CHECK(node.getPrevious() == nullptr);
  BOOST_CHECK(node.getNext() == nullptr);

  node.setData("modified");
  BOOST_CHECK(node.getData() == "modified");

  // Тестируем геттеры
  QNode *prev = node.getPrevious();
  QNode *next = node.getNext();
  BOOST_CHECK(prev == nullptr);
  BOOST_CHECK(next == nullptr);
}

BOOST_AUTO_TEST_CASE(TestQueueCopyAndAssignment) {
  Queue queue1;
  BOOST_CHECK(queue1.create("A"));
  BOOST_CHECK(queue1.push("B"));
  BOOST_CHECK(queue1.push("C"));

  // Конструктор копирования
  Queue queue2(queue1);

  BOOST_CHECK(queue2.getHead() != nullptr);
  BOOST_CHECK(queue2.getHead()->getData() == "A");
  BOOST_CHECK(queue2.getTail()->getData() == "C");

  // Оператор присваивания с непустым левым операндом
  Queue queue3;
  BOOST_CHECK(queue3.create("X"));
  BOOST_CHECK(queue3.push("Y"));

  queue3 = queue1; // Теперь queue3 должен содержать A, B, C
  BOOST_CHECK(queue3.getHead() != nullptr);
  BOOST_CHECK(queue3.getHead()->getData() == "A");
  BOOST_CHECK(queue3.getTail()->getData() == "C");

  // Самоприсваивание
  queue3 = queue3;
  BOOST_CHECK(queue3.getHead() != nullptr);
  BOOST_CHECK(queue3.getHead()->getData() == "A");
}

BOOST_AUTO_TEST_CASE(TestQueueSetHeadTail) {
  Queue queue;
  BOOST_CHECK(queue.create("original"));

  QNode *newHead = new QNode("new_head", nullptr, nullptr);
  QNode *newTail = new QNode("new_tail", nullptr, nullptr);

  queue.setHead(newHead);
  queue.setTail(newTail);

  BOOST_CHECK(queue.getHead() == newHead);
  BOOST_CHECK(queue.getTail() == newTail);
  BOOST_CHECK(queue.getHead()->getData() == "new_head");
  BOOST_CHECK(queue.getTail()->getData() == "new_tail");

  queue.setHead(nullptr);
  queue.setTail(nullptr);
  delete newHead;
  delete newTail;
}

BOOST_AUTO_TEST_CASE(TestQueueRandomOperations) {
  Queue queue;
  const int OPERATIONS = 50;

  // Создаем начальную очередь
  BOOST_CHECK(queue.create(testDataGen.randomString(5)));

  for (int i = 0; i < OPERATIONS; ++i) {
    int operation = testDataGen.randomInt(0, 1);

    if (operation == 0) {
      // push
      string val = testDataGen.randomString(5);
      BOOST_CHECK(queue.push(val));
      BOOST_CHECK(queue.getTail()->getData() == val);
    } else if (operation == 1 && queue.getHead() != nullptr) {
      // pop
      string oldHead = queue.getHead()->getData();
      BOOST_CHECK(queue.pop());
      if (queue.getHead() != nullptr) {
        BOOST_CHECK(queue.getHead()->getData() != oldHead);
      }
    }
  }
}

BOOST_AUTO_TEST_CASE(TestQueuePrint) {
  Queue queue;
  BOOST_CHECK(queue.create("test1"));
  BOOST_CHECK(queue.push("test2"));
  BOOST_CHECK(queue.push("test3"));

  string output = captureOutput([&queue]() { queue.print(); });
  BOOST_CHECK(!output.empty());
  BOOST_CHECK(output.find("test1") != string::npos);
  BOOST_CHECK(output.find("test2") != string::npos);
  BOOST_CHECK(output.find("test3") != string::npos);
}

BOOST_AUTO_TEST_SUITE_END()

// ==================== STACK TESTS ====================

BOOST_AUTO_TEST_SUITE(StackTestSuite)

BOOST_AUTO_TEST_CASE(TestStackBasicOperations) {
  Stack stack;
  BOOST_CHECK(stack.create("first"));

  BOOST_CHECK(stack.getHead() != nullptr);
  BOOST_CHECK(stack.getHead()->getData() == "first");

  BOOST_CHECK(stack.push("second"));
  BOOST_CHECK(stack.push("third"));

  BOOST_CHECK(stack.getHead()->getData() == "third");
  BOOST_CHECK(stack.getHead()->getNext()->getData() == "second");

  // Извлечение
  BOOST_CHECK(stack.pop());
  BOOST_CHECK(stack.getHead()->getData() == "second");

  BOOST_CHECK(stack.pop());
  BOOST_CHECK(stack.getHead()->getData() == "first");

  BOOST_CHECK(stack.pop());
  BOOST_CHECK(stack.getHead() == nullptr);
}

BOOST_AUTO_TEST_CASE(TestStackNodeSetData) {
  SNode node("original", nullptr);
  BOOST_CHECK(node.getData() == "original");

  node.setData("modified");
  BOOST_CHECK(node.getData() == "modified");
}

BOOST_AUTO_TEST_CASE(TestStackCopyAndAssignment) {
  Stack stack1;
  BOOST_CHECK(stack1.create("A"));
  BOOST_CHECK(stack1.push("B"));
  BOOST_CHECK(stack1.push("C"));

  // Конструктор копирования
  Stack stack2(stack1);

  BOOST_CHECK(stack2.getHead() != nullptr);
  BOOST_CHECK(stack2.getHead()->getData() == "C");

  // Оператор присваивания с непустым левым операндом
  Stack stack3;
  BOOST_CHECK(stack3.create("X"));
  BOOST_CHECK(stack3.push("Y"));

  stack3 = stack1; // Теперь stack3 должен содержать C, B, A
  BOOST_CHECK(stack3.getHead() != nullptr);
  BOOST_CHECK(stack3.getHead()->getData() == "C");

  // Проверка очистки при присваивании
  SNode *secondNode = stack3.getHead()->getNext();
  BOOST_CHECK(secondNode != nullptr);
  BOOST_CHECK(secondNode->getData() == "B");

  // Самоприсваивание
  stack3 = stack3;
  BOOST_CHECK(stack3.getHead() != nullptr);
  BOOST_CHECK(stack3.getHead()->getData() == "C");
}

BOOST_AUTO_TEST_CASE(TestStackSetHead) {
  Stack stack;
  BOOST_CHECK(stack.create("original"));

  SNode *newHead = new SNode("new_head", nullptr);
  stack.setHead(newHead);

  BOOST_CHECK(stack.getHead() == newHead);
  BOOST_CHECK(stack.getHead()->getData() == "new_head");

  stack.setHead(nullptr);
  delete newHead;
}

BOOST_AUTO_TEST_CASE(TestStackRandomOperations) {
  Stack stack;
  const int OPERATIONS = 50;

  // Создаем начальный стек
  BOOST_CHECK(stack.create(testDataGen.randomString(5)));

  for (int i = 0; i < OPERATIONS; ++i) {
    int operation = testDataGen.randomInt(0, 1);

    if (operation == 0) {
      // push
      string val = testDataGen.randomString(5);
      BOOST_CHECK(stack.push(val));
      BOOST_CHECK(stack.getHead()->getData() == val);
    } else if (operation == 1 && stack.getHead() != nullptr) {
      // pop
      BOOST_CHECK(stack.pop());
    }
  }
}

BOOST_AUTO_TEST_CASE(TestStackPrint) {
  Stack stack;
  BOOST_CHECK(stack.create("test1"));
  BOOST_CHECK(stack.push("test2"));
  BOOST_CHECK(stack.push("test3"));

  string output = captureOutput([&stack]() { stack.print(); });
  BOOST_CHECK(!output.empty());
  BOOST_CHECK(output.find("test1") != string::npos);
  BOOST_CHECK(output.find("test2") != string::npos);
  BOOST_CHECK(output.find("test3") != string::npos);
}

BOOST_AUTO_TEST_SUITE_END()

// ==================== TREE TESTS ====================

BOOST_AUTO_TEST_SUITE(TreeTestSuite)

BOOST_AUTO_TEST_CASE(TestTreeBasicOperations) {
  RBTree tree;

  // Добавление
  BOOST_CHECK(tree.add(10));
  BOOST_CHECK(tree.add(5));
  BOOST_CHECK(tree.add(15));
  BOOST_CHECK(tree.add(3));
  BOOST_CHECK(tree.add(7));

  // Поиск
  BOOST_CHECK(treeContains(tree, 10));
  BOOST_CHECK(treeContains(tree, 5));
  BOOST_CHECK(treeContains(tree, 15));
  BOOST_CHECK(treeContains(tree, 3));
  BOOST_CHECK(treeContains(tree, 7));
  BOOST_CHECK(!treeContains(tree, 100)); // Несуществующий

  // Удаление
  BOOST_CHECK(tree.remove(5));
  BOOST_CHECK(!treeContains(tree, 5));

  BOOST_CHECK(tree.remove(10));
  BOOST_CHECK(!treeContains(tree, 10));

  // Остальные должны остаться
  BOOST_CHECK(treeContains(tree, 15));
  BOOST_CHECK(treeContains(tree, 3));
  BOOST_CHECK(treeContains(tree, 7));
}

BOOST_AUTO_TEST_CASE(TestTreeNodeSetData) {
  RBNode node(42, Color::RED, nullptr, nullptr, nullptr);
  BOOST_CHECK(node.getData() == 42);

  node.setData(100);
  BOOST_CHECK(node.getData() == 100);
}

BOOST_AUTO_TEST_CASE(TestTreeGetSetRoot) {
  RBTree tree;

  BOOST_CHECK(tree.getRoot() == nullptr);

  RBNode *newRoot = new RBNode(42, Color::BLACK, nullptr, nullptr, nullptr);
  tree.setRoot(newRoot);

  BOOST_CHECK(tree.getRoot() == newRoot);
  BOOST_CHECK(tree.getRoot()->getData() == 42);

  tree.setRoot(nullptr);
  delete newRoot;
}

BOOST_AUTO_TEST_CASE(TestTreeDeleteFixComplex) {
  RBTree tree;

  // Создаем сложное дерево для тестирования deleteFix
  // Добавляем элементы в определенном порядке для создания разных случаев
  for (int i = 1; i <= 20; i++) {
    BOOST_CHECK(tree.add(i));
  }

  // Удаляем несколько элементов, чтобы активировать разные ветки deleteFix
  BOOST_CHECK(tree.remove(5));
  BOOST_CHECK(tree.remove(10));
  BOOST_CHECK(tree.remove(15));
  BOOST_CHECK(tree.remove(3));
  BOOST_CHECK(tree.remove(7));
  BOOST_CHECK(tree.remove(12));
  BOOST_CHECK(tree.remove(18));

  // Проверяем, что остальные элементы все еще доступны
  BOOST_CHECK(treeContains(tree, 1));
  BOOST_CHECK(treeContains(tree, 2));
  BOOST_CHECK(treeContains(tree, 4));
  BOOST_CHECK(treeContains(tree, 6));
  BOOST_CHECK(treeContains(tree, 8));
  BOOST_CHECK(treeContains(tree, 9));
  BOOST_CHECK(treeContains(tree, 11));
  BOOST_CHECK(treeContains(tree, 13));
  BOOST_CHECK(treeContains(tree, 14));
  BOOST_CHECK(treeContains(tree, 16));
  BOOST_CHECK(treeContains(tree, 17));
  BOOST_CHECK(treeContains(tree, 19));
  BOOST_CHECK(treeContains(tree, 20));
}

BOOST_AUTO_TEST_CASE(TestTreeDeleteFixCase1) {
  // Случай 1: брат узла красный
  RBTree tree;

  // Создаем дерево, которое вызовет случай 1 при удалении
  // Нужна конфигурация где при удалении x, его брат w будет красным
  vector<int> values = {50, 30, 70, 20, 40, 60, 80, 10,
                        25, 35, 45, 55, 65, 75, 85};

  for (int val : values) {
    tree.add(val);
  }

  // Удаляем элемент, который вызовет случай 1
  BOOST_CHECK(tree.remove(10));
  BOOST_CHECK(tree.remove(20));
  BOOST_CHECK(tree.remove(25));

  // Проверяем, что дерево осталось валидным
  for (int val : {30, 35, 40, 45, 50, 55, 60, 65, 70, 75, 80, 85}) {
    BOOST_CHECK(treeContains(tree, val));
  }
}

BOOST_AUTO_TEST_CASE(TestTreeDeleteFixCase2) {
  // Случай 2: брат и его дети черные
  RBTree tree;

  // Создаем дерево, где при удалении оба ребенка брата будут черными
  vector<int> values = {50, 30, 70, 20, 40, 60, 80, 35, 45, 55, 65};

  for (int val : values) {
    tree.add(val);
  }

  // Удаляем элементы в определенном порядке
  BOOST_CHECK(tree.remove(35));
  BOOST_CHECK(tree.remove(45));
  BOOST_CHECK(tree.remove(20));

  // Проверяем дерево
  for (int val : {30, 40, 50, 55, 60, 65, 70, 80}) {
    BOOST_CHECK(treeContains(tree, val));
  }
}

BOOST_AUTO_TEST_CASE(TestTreeDeleteFixCase3) {
  // Случай 3: зеркальный случай 1
  RBTree tree;

  // Создаем дерево для зеркального случая (x - правый ребенок)
  vector<int> values = {50, 30, 70, 20, 40, 60, 80, 55, 65, 75, 85};

  for (int val : values) {
    tree.add(val);
  }

  // Удаляем элементы чтобы активировать зеркальный случай
  BOOST_CHECK(tree.remove(55));
  BOOST_CHECK(tree.remove(65));
  BOOST_CHECK(tree.remove(60));

  // Проверяем
  for (int val : {20, 30, 40, 50, 70, 75, 80, 85}) {
    BOOST_CHECK(treeContains(tree, val));
  }
}

BOOST_AUTO_TEST_CASE(TestTreeDeleteFixCase4) {
  // Случай 4: зеркальный случай 2
  RBTree tree;

  // Зеркальный случай где левый ребенок брата черный
  vector<int> values = {50, 30, 70, 20, 40, 60, 80, 25, 35, 55, 75};

  for (int val : values) {
    tree.add(val);
  }

  // Сложная последовательность удалений
  BOOST_CHECK(tree.remove(25));
  BOOST_CHECK(tree.remove(35));
  BOOST_CHECK(tree.remove(55));
  BOOST_CHECK(tree.remove(75));

  // Проверяем
  for (int val : {20, 30, 40, 50, 60, 70, 80}) {
    BOOST_CHECK(treeContains(tree, val));
  }
}

BOOST_AUTO_TEST_CASE(TestTreeComplexDeleteScenarios) {
  // Комплексный тест всех случаев deleteFix
  RBTree tree;

  // Добавляем много элементов
  for (int i = 1; i <= 100; i++) {
    tree.add(i);
  }

  // Удаляем в случайном порядке чтобы покрыть разные случаи
  vector<int> toRemove = {3,  7,  12, 18, 23, 29, 34, 41, 47,
                          53, 59, 64, 71, 76, 82, 88, 93, 97};

  for (int val : toRemove) {
    BOOST_CHECK(tree.remove(val));
  }

  // Проверяем что оставшиеся элементы доступны
  for (int i = 1; i <= 100; i++) {
    bool shouldExist =
        find(toRemove.begin(), toRemove.end(), i) == toRemove.end();
    BOOST_CHECK(treeContains(tree, i) == shouldExist);
  }
}

BOOST_AUTO_TEST_CASE(TestTreeDeleteSpecialCases) {
  // Тест специальных случаев удаления
  RBTree tree;

  // Случай: удаление корня с двумя детьми
  tree.add(50);
  tree.add(30);
  tree.add(70);
  tree.add(20);
  tree.add(40);
  tree.add(60);
  tree.add(80);

  BOOST_CHECK(tree.remove(50)); // Удаляем корень
  BOOST_CHECK(!treeContains(tree, 50));
  BOOST_CHECK(treeContains(tree, 30));
  BOOST_CHECK(treeContains(tree, 70));

  // Случай: удаление узла с одним ребенком
  BOOST_CHECK(tree.remove(20));
  BOOST_CHECK(!treeContains(tree, 20));

  // Случай: удаление красного листа
  tree.add(55);
  BOOST_CHECK(tree.remove(55));
  BOOST_CHECK(!treeContains(tree, 55));

  // Случай: удаление черного листа
  BOOST_CHECK(tree.remove(40));
  BOOST_CHECK(!treeContains(tree, 40));
}

BOOST_AUTO_TEST_CASE(TestTreeDeleteAndReadd) {
  // Тест удаления и повторного добавления
  RBTree tree;
  const int COUNT = 50;

  // Добавляем элементы
  for (int i = 0; i < COUNT; i++) {
    tree.add(i * 2); // Только четные
  }

  // Удаляем половину
  for (int i = 0; i < COUNT / 2; i++) {
    BOOST_CHECK(tree.remove(i * 4)); // Удаляем кратные 4
  }

  // Добавляем снова (включая удаленные)
  for (int i = 0; i < COUNT; i++) {
    tree.add(i); // Теперь все подряд
  }

  // Проверяем что все добавленные элементы есть
  for (int i = 0; i < COUNT; i++) {
    BOOST_CHECK(treeContains(tree, i));
  }
}

BOOST_AUTO_TEST_CASE(TestTreeRandomOperations) {
  RBTree tree;
  set<int> reference;
  const int OPERATIONS = 200;

  for (int i = 0; i < OPERATIONS; ++i) {
    int operation = testDataGen.randomInt(0, 2);
    int value = testDataGen.randomInt(1, 500);

    if (operation == 0) {
      // add
      bool treeResult = tree.add(value);
      bool refResult = reference.insert(value).second;
      BOOST_CHECK(treeResult == refResult);
      if (treeResult) {
        BOOST_CHECK(treeContains(tree, value));
      }
    } else if (operation == 1) {
      // remove
      bool treeResult = tree.remove(value);
      bool refResult = (reference.erase(value) > 0);
      BOOST_CHECK(treeResult == refResult);
    } else {
      // find
      bool inTree = treeContains(tree, value);
      bool inRef = reference.find(value) != reference.end();
      BOOST_CHECK(inTree == inRef);
    }
  }
}

BOOST_AUTO_TEST_CASE(TestTreePrint) {
  RBTree tree;
  BOOST_CHECK(tree.add(50));
  BOOST_CHECK(tree.add(30));
  BOOST_CHECK(tree.add(70));
  BOOST_CHECK(tree.add(20));
  BOOST_CHECK(tree.add(40));
  BOOST_CHECK(tree.add(60));
  BOOST_CHECK(tree.add(80));

  string output = tree.print();
  BOOST_CHECK(!output.empty());
  // Проверяем наличие некоторых ключевых слов в выводе
  BOOST_CHECK(output.find("Дерево") != string::npos ||
              output.find("Обход") != string::npos ||
              output.find("50") != string::npos);
}

BOOST_AUTO_TEST_CASE(TestTreeEmpty) {
  RBTree tree;

  // Поиск в пустом дереве
  RBNode *node = tree.find(42);
  BOOST_CHECK(node == nullptr);

  // Удаление из пустого дерева (не должно падать)
  BOOST_CHECK(!tree.remove(42));

  // Печать пустого дерева
  string output = tree.print();
  BOOST_CHECK(!output.empty());
  BOOST_CHECK(output.find("пустое") != string::npos);
}

BOOST_AUTO_TEST_SUITE_END()

// ==================== HASH TABLE CHAIN TESTS ====================

BOOST_AUTO_TEST_SUITE(HashTableChainTestSuite)

BOOST_AUTO_TEST_CASE(TestHashTableChainBasicOperations) {
  HashTableChain hashTable(10);

  // Вставка
  BOOST_CHECK(hashTable.insert("key1", "value1"));
  BOOST_CHECK(hashTable.insert("key2", "value2"));
  BOOST_CHECK(hashTable.insert("key3", "value3"));

  // Поиск (проверяем возвращаемое значение)
  string result = hashTable.find("key1");
  BOOST_CHECK(!result.empty());
  BOOST_CHECK(result == "value1");

  result = hashTable.find("key2");
  BOOST_CHECK(!result.empty());
  BOOST_CHECK(result == "value2");

  // Удаление
  BOOST_CHECK(hashTable.remove("key2"));
  result = hashTable.find("key2");
  BOOST_CHECK(result.empty());

  // Обновление
  BOOST_CHECK(hashTable.insert("key1", "new_value"));
  result = hashTable.find("key1");
  BOOST_CHECK(result == "new_value");
}

BOOST_AUTO_TEST_CASE(TestChainSetMethods) {
  Chain chain("key", "value");

  BOOST_CHECK(chain.getKey() == "key");
  BOOST_CHECK(chain.getData() == "value");

  chain.setKey("new_key");
  chain.setData("new_value");

  BOOST_CHECK(chain.getKey() == "new_key");
  BOOST_CHECK(chain.getData() == "new_value");

  chain.setNext(nullptr);
  BOOST_CHECK(chain.getNext() == nullptr);
}

BOOST_AUTO_TEST_CASE(TestHashTableChainGetMethods) {
  HashTableChain hashTable(5);

  BOOST_CHECK(hashTable.getSize() == 5);
  BOOST_CHECK(hashTable.getTable() != nullptr);
}

BOOST_AUTO_TEST_CASE(TestHashTableChainCopyAndAssignment) {
  HashTableChain table1(5);
  BOOST_CHECK(table1.insert("key1", "value1"));
  BOOST_CHECK(table1.insert("key2", "value2"));
  BOOST_CHECK(table1.insert("key3", "value3"));

  // Создаем коллизию
  BOOST_CHECK(table1.insert("abc", "value_abc"));
  BOOST_CHECK(table1.insert("cba", "value_cba")); // Возможная коллизия

  // Конструктор копирования
  HashTableChain table2(table1);

  string result = table2.find("key1");
  BOOST_CHECK(!result.empty());
  BOOST_CHECK(result == "value1");

  result = table2.find("key3");
  BOOST_CHECK(!result.empty());
  BOOST_CHECK(result == "value3");

  // Оператор присваивания с непустым левым операндом
  HashTableChain table3(2);
  BOOST_CHECK(table3.insert("old_key", "old_value"));

  table3 = table1;

  result = table3.find("key2");
  BOOST_CHECK(!result.empty());
  BOOST_CHECK(result == "value2");

  // Проверка очистки при присваивании
  result = table3.find("old_key");
  BOOST_CHECK(result.empty());

  // Самоприсваивание
  table3 = table3;
  result = table3.find("key1");
  BOOST_CHECK(!result.empty());
  BOOST_CHECK(result == "value1");
}

BOOST_AUTO_TEST_CASE(TestHashTableChainRemoveComplex) {
  HashTableChain hashTable(5);

  // Создаем цепочку из нескольких элементов
  BOOST_CHECK(hashTable.insert("key1", "value1"));
  BOOST_CHECK(hashTable.insert("key6", "value6")); // Возможная коллизия
  BOOST_CHECK(
      hashTable.insert("key11", "value11")); // Еще одна возможная коллизия

  // Удаляем элемент из середины цепочки
  BOOST_CHECK(hashTable.remove("key6"));

  // Проверяем, что другие элементы все еще доступны
  string result = hashTable.find("key1");
  BOOST_CHECK(!result.empty());
  BOOST_CHECK(result == "value1");

  result = hashTable.find("key11");
  BOOST_CHECK(!result.empty());
  BOOST_CHECK(result == "value11");

  // Удаляем несуществующий элемент
  BOOST_CHECK(!hashTable.remove("nonexistent"));

  // Удаляем первый элемент в цепочке
  BOOST_CHECK(hashTable.remove("key1"));
  result = hashTable.find("key1");
  BOOST_CHECK(result.empty());

  // Проверяем, что последний элемент все еще доступен
  result = hashTable.find("key11");
  BOOST_CHECK(!result.empty());
  BOOST_CHECK(result == "value11");
}

BOOST_AUTO_TEST_CASE(TestHashTableChainCollisions) {
  // Маленькая таблица для тестирования коллизий
  HashTableChain hashTable(3);

  BOOST_CHECK(hashTable.insert("key1", "value1"));
  BOOST_CHECK(hashTable.insert("key2", "value2"));
  BOOST_CHECK(hashTable.insert("key3", "value3"));
  BOOST_CHECK(hashTable.insert("key4", "value4")); // Должна быть коллизия

  // Проверяем все элементы
  string result;
  result = hashTable.find("key1");
  BOOST_CHECK(!result.empty());
  BOOST_CHECK(result == "value1");

  result = hashTable.find("key4");
  BOOST_CHECK(!result.empty());
  BOOST_CHECK(result == "value4");
}

BOOST_AUTO_TEST_CASE(TestHashTableChainRandomOperations) {
  HashTableChain hashTable(20);
  const int OPERATIONS = 50;

  vector<string> keys;
  vector<string> values;

  for (int i = 0; i < 10; ++i) {
    keys.push_back(testDataGen.randomString(5));
    values.push_back(testDataGen.randomString(8));
  }

  for (int i = 0; i < OPERATIONS; ++i) {
    int operation = testDataGen.randomInt(0, 2);

    if (operation == 0) {
      // insert
      int idx = testDataGen.randomInt(0, keys.size() - 1);
      BOOST_CHECK(hashTable.insert(keys[idx], values[idx]));

      // Проверяем, что элемент добавился
      string result = hashTable.find(keys[idx]);
      BOOST_CHECK(!result.empty());
      BOOST_CHECK(result == values[idx]);
    } else if (operation == 1) {
      // remove
      if (!keys.empty()) {
        int idx = testDataGen.randomInt(0, keys.size() - 1);
        hashTable.remove(keys[idx]);
      }
    } else {
      // find
      if (!keys.empty()) {
        int idx = testDataGen.randomInt(0, keys.size() - 1);
        hashTable.find(keys[idx]);
      }
    }
  }
}

BOOST_AUTO_TEST_CASE(TestHashTableChainPrint) {
  HashTableChain hashTable(5);
  BOOST_CHECK(hashTable.insert("key1", "value1"));
  BOOST_CHECK(hashTable.insert("key2", "value2"));
  BOOST_CHECK(hashTable.insert("key3", "value3"));

  string output = hashTable.print();
  BOOST_CHECK(!output.empty());
  BOOST_CHECK(output.find("key1") != string::npos ||
              output.find("value1") != string::npos);
  BOOST_CHECK(output.find("key2") != string::npos ||
              output.find("value2") != string::npos);
  BOOST_CHECK(output.find("key3") != string::npos ||
              output.find("value3") != string::npos);
}

BOOST_AUTO_TEST_SUITE_END()

// ==================== HASH TABLE FREE TESTS ====================

BOOST_AUTO_TEST_SUITE(HashTableFreeTestSuite)

BOOST_AUTO_TEST_CASE(TestHashTableFreeBasicOperations) {
  HashTableFree hashTable(10);

  // Вставка
  BOOST_CHECK(hashTable.insert("key1", "value1"));
  BOOST_CHECK(hashTable.insert("key2", "value2"));
  BOOST_CHECK(hashTable.insert("key3", "value3"));

  // Поиск
  string result = hashTable.find("key1");
  BOOST_CHECK(!result.empty());
  BOOST_CHECK(result == "value1");

  result = hashTable.find("key2");
  BOOST_CHECK(!result.empty());
  BOOST_CHECK(result == "value2");

  // Удаление
  BOOST_CHECK(hashTable.remove("key2"));
  result = hashTable.find("key2");
  BOOST_CHECK(result.empty());

  // Обновление существующего ключа
  BOOST_CHECK(hashTable.insert("key1", "new_value"));
  result = hashTable.find("key1");
  BOOST_CHECK(result == "new_value");
}

BOOST_AUTO_TEST_CASE(TestHashTableFreeGetMethods) {
  HashTableFree hashTable(5);

  BOOST_CHECK(hashTable.getSize() == 5);
  BOOST_CHECK(hashTable.getTable() != nullptr);
}

BOOST_AUTO_TEST_CASE(TestHashTableFreeUpdateExistingKey) {
  HashTableFree hashTable(5);

  // Вставляем ключ
  BOOST_CHECK(hashTable.insert("key1", "value1"));

  // Обновляем тот же ключ
  BOOST_CHECK(hashTable.insert("key1", "updated_value"));

  // Проверяем, что значение обновилось
  string result = hashTable.find("key1");
  BOOST_CHECK(result == "updated_value");
}

BOOST_AUTO_TEST_CASE(TestHashTableFreeRemoveNotFound) {
  HashTableFree hashTable(5);

  // Удаляем несуществующий ключ
  BOOST_CHECK(!hashTable.remove("nonexistent"));
}

BOOST_AUTO_TEST_CASE(TestHashTableFreeFindNotFound) {
  HashTableFree hashTable(5);

  // Ищем несуществующий ключ
  string result = hashTable.find("nonexistent");
  BOOST_CHECK(result.empty());
}

BOOST_AUTO_TEST_CASE(TestHashTableFreeCollisions) {
  HashTableFree hashTable(5);
  BOOST_CHECK(hashTable.insert("key1", "value1"));
  BOOST_CHECK(hashTable.insert("key2", "value2"));
  BOOST_CHECK(hashTable.insert("key3", "value3"));
  BOOST_CHECK(hashTable.insert("key4", "value4"));

  // Проверяем все элементы
  string result;
  result = hashTable.find("key1");
  BOOST_CHECK(!result.empty());
  BOOST_CHECK(result == "value1");

  result = hashTable.find("key4");
  BOOST_CHECK(!result.empty());
  BOOST_CHECK(result == "value4");
}

BOOST_AUTO_TEST_CASE(TestHashTableFreeCopyAndAssignment) {
  HashTableFree table1(5);
  BOOST_CHECK(table1.insert("key1", "value1"));
  BOOST_CHECK(table1.insert("key2", "value2"));

  // Конструктор копирования
  HashTableFree table2(table1);

  string result = table2.find("key1");
  BOOST_CHECK(!result.empty());
  BOOST_CHECK(result == "value1");

  // Оператор присваивания
  HashTableFree table3(2);
  table3 = table1;

  result = table3.find("key2");
  BOOST_CHECK(!result.empty());
  BOOST_CHECK(result == "value2");
}

BOOST_AUTO_TEST_CASE(TestHashTableFreeRandomOperations) {
  HashTableFree hashTable(
      50); // Увеличили размер для предотвращения переполнения
  const int OPERATIONS = 50;

  vector<string> keys;
  vector<string> values;

  for (int i = 0; i < 10; ++i) {
    keys.push_back(testDataGen.randomString(5));
    values.push_back(testDataGen.randomString(8));
  }

  for (int i = 0; i < OPERATIONS; ++i) {
    int operation = testDataGen.randomInt(0, 2);

    if (operation == 0) {
      // insert
      int idx = testDataGen.randomInt(0, keys.size() - 1);
      bool inserted = hashTable.insert(keys[idx], values[idx]);
      BOOST_CHECK(inserted);

      // Проверяем, что элемент добавился
      if (inserted) {
        string result = hashTable.find(keys[idx]);
        BOOST_CHECK(!result.empty());
        BOOST_CHECK(result == values[idx]);
      }
    } else if (operation == 1) {
      // remove
      if (!keys.empty()) {
        int idx = testDataGen.randomInt(0, keys.size() - 1);
        hashTable.remove(keys[idx]);
      }
    } else {
      // find
      if (!keys.empty()) {
        int idx = testDataGen.randomInt(0, keys.size() - 1);
        hashTable.find(keys[idx]);
      }
    }
  }
}

BOOST_AUTO_TEST_CASE(TestHashTableFreePrint) {
  HashTableFree hashTable(5);
  BOOST_CHECK(hashTable.insert("key1", "value1"));
  BOOST_CHECK(hashTable.insert("key2", "value2"));
  BOOST_CHECK(hashTable.insert("key3", "value3"));

  string output = hashTable.print();
  BOOST_CHECK(!output.empty());
  BOOST_CHECK(output.find("key1") != string::npos ||
              output.find("value1") != string::npos);
  BOOST_CHECK(output.find("key2") != string::npos ||
              output.find("value2") != string::npos);
  BOOST_CHECK(output.find("key3") != string::npos ||
              output.find("value3") != string::npos);
}

BOOST_AUTO_TEST_SUITE_END()

BOOST_AUTO_TEST_SUITE(IntegrationTestSuite)

BOOST_AUTO_TEST_CASE(TestDataTransferBetweenStructures) {
  // Создаем данные в массиве
  Array sourceArray;
  const int DATA_SIZE = 10;

  for (int i = 0; i < DATA_SIZE; ++i) {
    sourceArray.pushEnd("data_" + to_string(i));
  }

  // Переносим в список
  FList targetList;
  if (sourceArray.getSize() > 0) {
    BOOST_CHECK(targetList.create(sourceArray.get(0)));
    for (size_t i = 1; i < sourceArray.getSize(); ++i) {
      BOOST_CHECK(targetList.addTail(sourceArray.get(i)));
    }
  }

  // Проверяем
  FLNode *current = targetList.getHead();
  for (size_t i = 0; i < sourceArray.getSize(); ++i) {
    BOOST_CHECK(current != nullptr);
    BOOST_CHECK(current->getData() == sourceArray.get(i));
    current = current->getNext();
  }

  BOOST_CHECK(current == nullptr);
}

BOOST_AUTO_TEST_CASE(TestArrayToListAndBack) {
  // Создаем массив со случайными данными
  Array arr;
  const int COUNT = 10;

  for (int i = 0; i < COUNT; ++i) {
    arr.pushEnd(testDataGen.randomString(5));
  }

  // Копируем в список
  LList list;
  if (arr.getSize() > 0) {
    BOOST_CHECK(list.create(arr.get(0)));
    for (size_t i = 1; i < arr.getSize(); ++i) {
      BOOST_CHECK(list.addTail(arr.get(i)));
    }
  }

  // Проверяем соответствие
  LLNode *node = list.getHead();
  for (size_t i = 0; i < arr.getSize(); ++i) {
    BOOST_REQUIRE(node != nullptr);
    BOOST_CHECK(node->getData() == arr.get(i));
    node = node->getNext();
  }
  BOOST_CHECK(node == nullptr);
}

BOOST_AUTO_TEST_SUITE_END()



// ==================== БЕНЧМАРК ТЕСТЫ ====================

BOOST_AUTO_TEST_CASE(MasterBenchmarkTest) {
  const int BENCHMARK_SIZE = 10000;
  const int REPEATS = 3;

  BOOST_TEST_MESSAGE("\n=== BENCHMARK ===");
  BOOST_TEST_MESSAGE("Тестируем " << BENCHMARK_SIZE
                                  << " операций для каждой структуры");
  BOOST_TEST_MESSAGE("Измерения повторяются "
                     << REPEATS << " раза, берется среднее значение\n");

  // функция для измерения времени
  auto measureTime = [REPEATS](function<void()> func) -> double {
    double totalSeconds = 0;
    for (int r = 0; r < REPEATS; ++r) {
      auto start = chrono::high_resolution_clock::now();
      func();
      auto end = chrono::high_resolution_clock::now();
      chrono::duration<double> elapsed = end - start;
      totalSeconds += elapsed.count();
    }
    return totalSeconds / REPEATS;
  };

  // Array benchmark
  {
    double seconds = measureTime([&]() {
      Array benchArray;
      for (int i = 0; i < BENCHMARK_SIZE; ++i) {
        benchArray.pushEnd("bench_" + to_string(i));
      }
    });

    double opsPerSec = BENCHMARK_SIZE / seconds;
    BOOST_TEST_MESSAGE("Array pushEnd:    "
                       << fixed << setprecision(6) << seconds << " сек, "
                       << setprecision(0) << opsPerSec << " оп/сек");
  }

  // FList benchmark
  {
    double seconds = measureTime([&]() {
      FList benchList;
      benchList.create("bench_0");
      for (int i = 1; i < BENCHMARK_SIZE; ++i) {
        benchList.addTail("bench_" + to_string(i));
      }
    });

    double opsPerSec = (BENCHMARK_SIZE - 1) / seconds;
    BOOST_TEST_MESSAGE("FList addTail:    "
                       << fixed << setprecision(6) << seconds << " сек, "
                       << setprecision(0) << opsPerSec << " оп/сек");
  }

  // LList benchmark
  {
    double seconds = measureTime([&]() {
      LList benchList;
      benchList.create("bench_0");
      for (int i = 1; i < BENCHMARK_SIZE; ++i) {
        benchList.addTail("bench_" + to_string(i));
      }
    });

    double opsPerSec = (BENCHMARK_SIZE - 1) / seconds;
    BOOST_TEST_MESSAGE("LList addTail:    "
                       << fixed << setprecision(6) << seconds << " сек, "
                       << setprecision(0) << opsPerSec << " оп/сек");
  }

  // Queue benchmark
  {
    double seconds = measureTime([&]() {
      Queue benchQueue;
      benchQueue.create("bench_0");
      for (int i = 1; i < BENCHMARK_SIZE; ++i) {
        benchQueue.push("bench_" + to_string(i));
      }
    });

    double opsPerSec = (BENCHMARK_SIZE - 1) / seconds;
    BOOST_TEST_MESSAGE("Queue push:       "
                       << fixed << setprecision(6) << seconds << " сек, "
                       << setprecision(0) << opsPerSec << " оп/сек");
  }

  // Stack benchmark
  {
    double seconds = measureTime([&]() {
      Stack benchStack;
      benchStack.create("bench_0");
      for (int i = 1; i < BENCHMARK_SIZE; ++i) {
        benchStack.push("bench_" + to_string(i));
      }
    });

    double opsPerSec = (BENCHMARK_SIZE - 1) / seconds;
    BOOST_TEST_MESSAGE("Stack push:       "
                       << fixed << setprecision(6) << seconds << " сек, "
                       << setprecision(0) << opsPerSec << " оп/сек");
  }

  // Tree benchmark
  {
    double secondsAdd = measureTime([&]() {
      RBTree benchTree;
      for (int i = 0; i < BENCHMARK_SIZE; ++i) {
        benchTree.add(i);
      }
    });

    double opsPerSecAdd = BENCHMARK_SIZE / secondsAdd;
    BOOST_TEST_MESSAGE("Tree add:         "
                       << fixed << setprecision(6) << secondsAdd << " сек, "
                       << setprecision(0) << opsPerSecAdd << " оп/сек");

    // Подготовка дерева для поиска
    RBTree searchTree;
    for (int i = 0; i < BENCHMARK_SIZE; ++i) {
      searchTree.add(i);
    }

    double secondsFind = measureTime([&]() {
      int found = 0;
      for (int i = 0; i < BENCHMARK_SIZE / 10; ++i) {
        if (searchTree.find(i * 10) != nullptr) {
          found++;
        }
      }
    });

    double opsPerSecFind = (BENCHMARK_SIZE / 10) / secondsFind;
    BOOST_TEST_MESSAGE("Tree find:        "
                       << fixed << setprecision(6) << secondsFind << " сек, "
                       << setprecision(0) << opsPerSecFind << " оп/сек");
  }

  // HashTableChain benchmark
  {
    double secondsInsert = measureTime([&]() {
      HashTableChain benchHash(BENCHMARK_SIZE * 2);
      for (int i = 0; i < BENCHMARK_SIZE; ++i) {
        benchHash.insert("key_" + to_string(i), "value_" + to_string(i));
      }
    });

    double opsPerSecInsert = BENCHMARK_SIZE / secondsInsert;
    BOOST_TEST_MESSAGE("HashChain insert: "
                       << fixed << setprecision(6) << secondsInsert << " сек, "
                       << setprecision(0) << opsPerSecInsert << " оп/сек");

    // Подготовка таблицы для поиска
    HashTableChain searchHash(BENCHMARK_SIZE * 2);
    for (int i = 0; i < BENCHMARK_SIZE; ++i) {
      searchHash.insert("key_" + to_string(i), "value_" + to_string(i));
    }

    double secondsFind = measureTime([&]() {
      int found = 0;
      for (int i = 0; i < BENCHMARK_SIZE / 10; ++i) {
        if (!searchHash.find("key_" + to_string(i * 10)).empty()) {
          found++;
        }
      }
    });

    double opsPerSecFind = (BENCHMARK_SIZE / 10) / secondsFind;
    BOOST_TEST_MESSAGE("HashChain find:   "
                       << fixed << setprecision(6) << secondsFind << " сек, "
                       << setprecision(0) << opsPerSecFind << " оп/сек");
  }

  // HashTableFree benchmark
  {
    double secondsInsert = measureTime([&]() {
      HashTableFree benchHash(BENCHMARK_SIZE * 3);
      for (int i = 0; i < BENCHMARK_SIZE; ++i) {
        benchHash.insert("key_" + to_string(i), "value_" + to_string(i));
      }
    });

    double opsPerSecInsert = BENCHMARK_SIZE / secondsInsert;
    BOOST_TEST_MESSAGE("HashFree insert:  "
                       << fixed << setprecision(6) << secondsInsert << " сек, "
                       << setprecision(0) << opsPerSecInsert << " оп/сек");

    // Подготовка таблицы для поиска
    HashTableFree searchHash(BENCHMARK_SIZE * 3);
    for (int i = 0; i < BENCHMARK_SIZE; ++i) {
      searchHash.insert("key_" + to_string(i), "value_" + to_string(i));
    }

    double secondsFind = measureTime([&]() {
      int found = 0;
      for (int i = 0; i < BENCHMARK_SIZE / 10; ++i) {
        if (!searchHash.find("key_" + to_string(i * 10)).empty()) {
          found++;
        }
      }
    });

    double opsPerSecFind = (BENCHMARK_SIZE / 10) / secondsFind;
    BOOST_TEST_MESSAGE("HashFree find:    "
                       << fixed << setprecision(6) << secondsFind << " сек, "
                       << setprecision(0) << opsPerSecFind << " оп/сек");
  }

  BOOST_TEST_MESSAGE("\n=== БЕНЧМАРК ЗАВЕРШЕН ===");
}

// ==================== ФИНАЛЬНЫЙ ТЕСТ ====================

BOOST_AUTO_TEST_CASE(FinalComprehensiveTest) {
  // Простой тест всех структур
  Array arr;
  arr.pushEnd("test");
  BOOST_CHECK(arr.getSize() == 1);

  FList flist;
  BOOST_CHECK(flist.create("test"));
  BOOST_CHECK(flist.getHead() != nullptr);

  LList llist;
  BOOST_CHECK(llist.create("test"));
  BOOST_CHECK(llist.getHead() != nullptr);

  Queue queue;
  BOOST_CHECK(queue.create("test"));
  BOOST_CHECK(queue.getHead() != nullptr);

  Stack stack;
  BOOST_CHECK(stack.create("test"));
  BOOST_CHECK(stack.getHead() != nullptr);

  RBTree tree;
  BOOST_CHECK(tree.add(42));
  BOOST_CHECK(tree.find(42) != nullptr);

  HashTableChain chainTable(10);
  BOOST_CHECK(chainTable.insert("key", "value"));

  HashTableFree freeTable(10);
  BOOST_CHECK(freeTable.insert("key", "value"));

  BOOST_CHECK(true);
}

/*

g++ -std=c++11 -fprofile-arcs -ftest-coverage -g -O0 test.cpp Array.cpp FList.cpp LList.cpp Queue.cpp Steck.cpp Tree.cpp hashTableChain.cpp hashTableFree.cpp -o test -lboost_unit_test_framework -lboost_timer -lboost_system
./test --log_level=message
lcov --capture --directory . --output-file coverage.info --ignore-errors
mismatch,gcov,source lcov --remove coverage.info '/usr/*' '* /boost/ *'
--output-file coverage.filtered.info genhtml coverage.filtered.info
--output-directory coverage_report

*/