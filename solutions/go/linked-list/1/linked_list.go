package linkedlist

import "errors"

var ErrEmptyList = errors.New("list is empty")

type Node[T comparable] struct {
	Value T
	next  *Node[T]
	prev  *Node[T]
}

type List[T comparable] struct {
	head *Node[T]
	tail *Node[T]
}

func NewList[T comparable](elements ...T) *List[T] {
	list := &List[T]{}
	for _, el := range elements {
		list.Push(el)
	}
	return list
}

// Next retorna o ponteiro para o próximo nó.
func (n *Node[T]) Next() *Node[T] {
	if n == nil {
		return nil
	}
	return n.next
}

func (n *Node[T]) Prev() *Node[T] {
	if n == nil {
		return nil
	}
	return n.prev
}

func (l *List[T]) Unshift(v T) {
	newNode := &Node[T]{Value: v, next: l.head}
	if l.head != nil {
		l.head.prev = newNode
	} else {
		l.tail = newNode
	}
	l.head = newNode
}

func (l *List[T]) Push(v T) {
	newNode := &Node[T]{Value: v, prev: l.tail}
	if l.tail != nil {
		l.tail.next = newNode
	} else {
		l.head = newNode
	}
	l.tail = newNode
}

func (l *List[T]) Shift() (T, error) {
	var zero T
	if l.head == nil {
		return zero, ErrEmptyList
	}

	val := l.head.Value
	l.head = l.head.next
	if l.head != nil {
		l.head.prev = nil
	} else {
		l.tail = nil
	}
	return val, nil
}

func (l *List[T]) Pop() (T, error) {
	var zero T
	if l.tail == nil {
		return zero, ErrEmptyList
	}

	val := l.tail.Value
	l.tail = l.tail.prev
	if l.tail != nil {
		l.tail.next = nil
	} else {
		l.head = nil
	}
	return val, nil
}

func (l *List[T]) Reverse() {
	curr := l.head
	for curr != nil {
		curr.prev, curr.next = curr.next, curr.prev
		curr = curr.prev // Avança para o próximo nó original
	}
	l.head, l.tail = l.tail, l.head
}

func (l *List[T]) First() *Node[T] {
	return l.head
}

func (l *List[T]) Last() *Node[T] {
	return l.tail
}

func (n *Node[T]) First() *Node[T] {
	if n == nil {
		return nil
	}
	curr := n
	for curr.prev != nil {
		curr = curr.prev
	}
	return curr
}

func (n *Node[T]) Last() *Node[T] {
	if n == nil {
		return nil
	}
	curr := n
	for curr.next != nil {
		curr = curr.next
	}
	return curr
}

func (l *List[T]) Count() int {
	count := 0
	for curr := l.head; curr != nil; curr = curr.next {
		count++
	}
	return count
}

func (l *List[T]) Delete(v T) bool {
	for curr := l.head; curr != nil; curr = curr.next {
		if curr.Value == v {
			if curr.prev != nil {
				curr.prev.next = curr.next
			} else {
				l.head = curr.next
			}

			if curr.next != nil {
				curr.next.prev = curr.prev
			} else {
				l.tail = curr.prev
			}
			return true
		}
	}
	return false
}
