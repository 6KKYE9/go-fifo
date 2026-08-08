package main

import "testing"

func TestFifoOrder(t *testing.T) {
	r := NewRing(3)
	r.Push(1)
	r.Push(2)
	r.Push(3)
	if r.Len() != 3 {
		t.Fatalf("该有 3 个，实际 %d", r.Len())
	}
	if !r.Full() {
		t.Fatal("写满 3 个后该 Full")
	}
	// 再写一个会覆盖最旧的 1
	r.Push(4)
	if r.Len() != 3 {
		t.Fatalf("覆盖后还是 3 个，得到 %d", r.Len())
	}
	got := r.Items()
	want := []int{2, 3, 4}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("Items 该是 %v，得到 %v", want, got)
		}
	}
	v, err := r.Pop()
	if err != nil || v != 2 {
		t.Errorf("Pop 该出 2，得到 %d err=%v", v, err)
	}
}

func TestPopEmpty(t *testing.T) {
	r := NewRing(2)
	if _, err := r.Pop(); err != ErrEmpty {
		t.Error("空队列 Pop 该报错")
	}
}

func TestWrapAround(t *testing.T) {
	r := NewRing(2)
	for i := 0; i < 5; i++ {
		r.Push(i)
	}
	// 容量 2，保留最后两个：3,4
	got := r.Items()
	if len(got) != 2 || got[0] != 3 || got[1] != 4 {
		t.Errorf("绕圈后该是 [3 4]，得到 %v", got)
	}
}
