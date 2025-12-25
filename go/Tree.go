package main

type Color int

const (
	RED Color = iota
	BLACK
)

type RBNode struct {
	data   int
	color  Color
	parent *RBNode
	left   *RBNode
	right  *RBNode
}

func NewRBNode(value int, nodeColor Color, parentNode, leftNode, rightNode *RBNode) *RBNode {
	return &RBNode{
		data:   value,
		color:  nodeColor,
		parent: parentNode,
		left:   leftNode,
		right:  rightNode,
	}
}

func (n *RBNode) GetData() int {
	return n.data
}

func (n *RBNode) GetColor() Color {
	return n.color
}

func (n *RBNode) GetParent() *RBNode {
	return n.parent
}

func (n *RBNode) GetLeft() *RBNode {
	return n.left
}

func (n *RBNode) GetRight() *RBNode {
	return n.right
}

func (n *RBNode) SetData(newData int) {
	n.data = newData
}

func (n *RBNode) SetColor(newColor Color) {
	n.color = newColor
}

func (n *RBNode) SetParent(newParent *RBNode) {
	n.parent = newParent
}

func (n *RBNode) SetLeft(newLeft *RBNode) {
	n.left = newLeft
}

func (n *RBNode) SetRight(newRight *RBNode) {
	n.right = newRight
}

type RBTree struct {
	root *RBNode
	size int // Добавляем поле для хранения размера
}

func NewRBTree() *RBTree {
	return &RBTree{
		root: nil,
		size: 0,
	}
}

func (t *RBTree) GetRoot() *RBNode {
	return t.root
}

func (t *RBTree) SetRoot(newRoot *RBNode) {
	t.root = newRoot
}

func (t *RBTree) Size() int {
	return t.size
}

func (t *RBTree) leftRotate(x *RBNode) bool {
	if x == nil || x.right == nil {
		return false
	}

	y := x.right
	x.right = y.left
	if y.left != nil {
		y.left.parent = x
	}
	y.parent = x.parent
	if x.parent == nil {
		t.root = y
	} else {
		if x == x.parent.left {
			x.parent.left = y
		} else {
			x.parent.right = y
		}
	}
	y.left = x
	x.parent = y
	return true
}

func (t *RBTree) rightRotate(x *RBNode) bool {
	if x == nil || x.left == nil {
		return false
	}

	y := x.left
	x.left = y.right
	if y.right != nil {
		y.right.parent = x
	}
	y.parent = x.parent
	if x.parent == nil {
		t.root = y
	} else {
		if x == x.parent.left {
			x.parent.left = y
		} else {
			x.parent.right = y
		}
	}
	y.right = x
	x.parent = y
	return true
}

func (t *RBTree) fixAdd(z *RBNode) {
	for z.parent != nil && z.parent.color == RED {
		if z.parent.parent == nil {
			break
		}

		if z.parent == z.parent.parent.left {
			y := z.parent.parent.right

			if y != nil && y.color == RED {
				z.parent.color = BLACK
				y.color = BLACK
				z.parent.parent.color = RED
				z = z.parent.parent
			} else {
				if z == z.parent.right {
					z = z.parent
					t.leftRotate(z)
				}
				z.parent.color = BLACK
				z.parent.parent.color = RED
				t.rightRotate(z.parent.parent)
			}
		} else {
			y := z.parent.parent.left

			if y != nil && y.color == RED {
				z.parent.color = BLACK
				y.color = BLACK
				z.parent.parent.color = RED
				z = z.parent.parent
			} else {
				if z == z.parent.left {
					z = z.parent
					t.rightRotate(z)
				}
				z.parent.color = BLACK
				z.parent.parent.color = RED
				t.leftRotate(z.parent.parent)
			}
		}

		if z == t.root {
			break
		}
	}
	t.root.color = BLACK
}

func (t *RBTree) Add(value int) bool {
	newNode := NewRBNode(value, RED, nil, nil, nil)
	if t.root == nil {
		newNode.color = BLACK
		t.root = newNode
		t.size = 1
		return true
	}

	address := t.root
	for {
		if value < address.data {
			if address.left == nil {
				newNode.parent = address
				address.left = newNode
				t.fixAdd(newNode)
				t.size++
				return true
			} else {
				address = address.left
			}
		} else if value > address.data {
			if address.right == nil {
				newNode.parent = address
				address.right = newNode
				t.fixAdd(newNode)
				t.size++
				return true
			} else {
				address = address.right
			}
		} else {
			// Значение уже существует, не добавляем
			return false
		}
	}
}

func (t *RBTree) Find(value int) (*RBNode, bool) {
	if t.root == nil {
		return nil, false
	}

	address := t.root
	for address != nil {
		if value == address.data {
			return address, true
		} else if value < address.data {
			address = address.left
		} else {
			address = address.right
		}
	}

	return nil, false
}

func (t *RBTree) treeMinimum(node *RBNode) *RBNode {
	if node == nil {
		return nil
	}
	address := node
	for address.left != nil {
		address = address.left
	}
	return address
}

func (t *RBTree) deleteFix(x *RBNode) {
	for x != t.root && x != nil && x.color == BLACK {
		if x == x.parent.left {
			w := x.parent.right
			if w == nil {
				break
			}

			if w.color == RED {
				w.color = BLACK
				x.parent.color = RED
				t.leftRotate(x.parent)
				w = x.parent.right
				if w == nil {
					break
				}
			}

			leftBlack := (w.left == nil) || (w.left.color == BLACK)
			rightBlack := (w.right == nil) || (w.right.color == BLACK)

			if leftBlack && rightBlack {
				w.color = RED
				x = x.parent
			} else {
				if rightBlack {
					if w.left != nil {
						w.left.color = BLACK
					}
					w.color = RED
					t.rightRotate(w)
					w = x.parent.right
					if w == nil {
						break
					}
				}
				w.color = x.parent.color
				x.parent.color = BLACK
				if w.right != nil {
					w.right.color = BLACK
				}
				t.leftRotate(x.parent)
				x = t.root
			}
		} else {
			// симметричный код для правого случая
			w := x.parent.left
			if w == nil {
				break
			}

			if w.color == RED {
				w.color = BLACK
				x.parent.color = RED
				t.rightRotate(x.parent)
				w = x.parent.left
				if w == nil {
					break
				}
			}

			leftBlack := (w.left == nil) || (w.left.color == BLACK)
			rightBlack := (w.right == nil) || (w.right.color == BLACK)

			if leftBlack && rightBlack {
				w.color = RED
				x = x.parent
			} else {
				if leftBlack {
					if w.right != nil {
						w.right.color = BLACK
					}
					w.color = RED
					t.leftRotate(w)
					w = x.parent.left
					if w == nil {
						break
					}
				}
				w.color = x.parent.color
				x.parent.color = BLACK
				if w.left != nil {
					w.left.color = BLACK
				}
				t.rightRotate(x.parent)
				x = t.root
			}
		}
	}
	if x != nil {
		x.color = BLACK
	}
}

func (t *RBTree) transplant(u, v *RBNode) {
	if u.parent == nil {
		t.root = v
	} else if u == u.parent.left {
		u.parent.left = v
	} else {
		u.parent.right = v
	}

	if v != nil {
		v.parent = u.parent
	}
}

func (t *RBTree) Remove(value int) bool {
	z, found := t.Find(value)
	if !found {
		return false
	}

	y := z
	yOriginalColor := y.color
	var x *RBNode

	if z.left == nil {
		x = z.right
		t.transplant(z, z.right)
	} else if z.right == nil {
		x = z.left
		t.transplant(z, z.left)
	} else {
		y = t.treeMinimum(z.right)
		yOriginalColor = y.color
		x = y.right

		if y.parent != z {
			t.transplant(y, y.right)
			y.right = z.right
			if y.right != nil {
				y.right.parent = y
			}
		}

		t.transplant(z, y)
		y.left = z.left
		if y.left != nil {
			y.left.parent = y
		}
		y.color = z.color
	}

	if yOriginalColor == BLACK {
		t.deleteFix(x)
	}

	t.size--
	return true
}

func (t *RBTree) GetHeight() int {
	return t.getHeight(t.root)
}

func (t *RBTree) getHeight(node *RBNode) int {
	if node == nil {
		return 0
	}
	leftHeight := t.getHeight(node.left)
	rightHeight := t.getHeight(node.right)
	if leftHeight > rightHeight {
		return leftHeight + 1
	}
	return rightHeight + 1
}

func (t *RBTree) InOrder() []int {
	result := make([]int, 0)
	t.inOrder(t.root, &result)
	return result
}

func (t *RBTree) inOrder(node *RBNode, result *[]int) {
	if node == nil {
		return
	}
	t.inOrder(node.left, result)
	*result = append(*result, node.data)
	t.inOrder(node.right, result)
}

func (t *RBTree) PreOrder() []int {
	result := make([]int, 0)
	t.preOrder(t.root, &result)
	return result
}

func (t *RBTree) preOrder(node *RBNode, result *[]int) {
	if node == nil {
		return
	}
	*result = append(*result, node.data)
	t.preOrder(node.left, result)
	t.preOrder(node.right, result)
}

func (t *RBTree) PostOrder() []int {
	result := make([]int, 0)
	t.postOrder(t.root, &result)
	return result
}

func (t *RBTree) postOrder(node *RBNode, result *[]int) {
	if node == nil {
		return
	}
	t.postOrder(node.left, result)
	t.postOrder(node.right, result)
	*result = append(*result, node.data)
}
