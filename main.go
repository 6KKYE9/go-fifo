package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "用法: fifo <容量> <数字...>")
		os.Exit(2)
	}
	cap, err := strconv.Atoi(os.Args[1])
	if err != nil || cap <= 0 {
		fmt.Fprintln(os.Stderr, "容量得是正整数")
		os.Exit(1)
	}
	r := NewRing(cap)
	for _, s := range os.Args[2:] {
		n, e := strconv.Atoi(s)
		if e != nil {
			fmt.Fprintln(os.Stderr, "只接受整数")
			os.Exit(1)
		}
		r.Push(n)
	}
	fmt.Println("队列内容(从旧到新):", strings.Trim(fmt.Sprint(r.Items()), "[]"))
}
