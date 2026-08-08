package main

import "errors"

var ErrEmpty = errors.New("fifo: 队列为空")
var ErrFull = errors.New("fifo: 队列已满")

// Ring 一个固定容量的环形队列，写满后再写会覆盖最旧的元素。
type Ring struct {
	buf  []int
	head int // 下一个读的位置
	tail int // 下一个写的位置
	size int
	cap  int
}

func NewRing(capacity int) *Ring {
	return &Ring{buf: make([]int, capacity), cap: capacity}
}

// Push 入队，满了就覆盖最旧的
func (r *Ring) Push(v int) {
	if r.size == r.cap {
		// 覆盖 head 位置，并整体往前挪
		r.buf[r.head] = v
		r.head = (r.head + 1) % r.cap
		r.tail = r.head
		return
	}
	r.buf[r.tail] = v
	r.tail = (r.tail + 1) % r.cap
	r.size++
}

// Pop 出队，空了报错
func (r *Ring) Pop() (int, error) {
	if r.size == 0 {
		return 0, ErrEmpty
	}
	v := r.buf[r.head]
	r.head = (r.head + 1) % r.cap
	r.size--
	return v, nil
}

func (r *Ring) Len() int   { return r.size }
func (r *Ring) Cap() int   { return r.cap }
func (r *Ring) Full() bool { return r.size == r.cap }

// Items 按从旧到新返回当前所有元素
func (r *Ring) Items() []int {
	out := make([]int, 0, r.size)
	for i := 0; i < r.size; i++ {
		out = append(out, r.buf[(r.head+i)%r.cap])
	}
	return out
}
