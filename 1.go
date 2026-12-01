package main

import (
	"container/heap"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	FILENAME = "1.txt"
)

func readInput() ([]string, error) {
	stream, err := os.ReadFile(FILENAME)
	if err != nil {
		return []string{}, fmt.Errorf("failed to open file: %w", err)
	}
	all := string(stream)
	input := strings.Split(all, "\n")
	return input, nil
}

type element struct {
	key   int
	count int
}

type Heap struct {
	store []*element
	isMin bool
}

func (h *Heap) Len() int { return len((*h).store) }
func (h *Heap) Less(i, j int) bool {
	if h.isMin {
		return (*h).store[i].count < (*h).store[j].count
	}
	return (*h).store[i].count > (*h).store[j].count
}
func (h *Heap) Swap(i, j int) { (*h).store[i], (*h).store[j] = (*h).store[j], (*h).store[i] }
func (h *Heap) Push(x any) {
	tmpStore := append((*h).store, x.(*element))
	(*h).store = tmpStore
}
func (h *Heap) Pop() any {
	n := len((*h).store)
	if len((*h).store) > 0 {
		el := (*h).store[n-1]
		(*h).store = (*h).store[0 : n-1]
		return el
	}
	return nil
}

func NewHeap(input []string, isMin bool) (*Heap, error) {

	counter := make(map[string]int)
	for _, i := range input {
		counter[i] += 1
	}
	h := &Heap{isMin: isMin}
	heap.Init(h)
	for key, value := range counter {
		keyInt, err := strconv.Atoi(key)
		if err != nil {
			return nil, fmt.Errorf("failed to parse key: %s: %w", key, err)
		}
		heap.Push(h, &element{keyInt, value})
	}
	return h, nil
}

func part1() {
	input, err := readInput()
	if err != nil {
		panic(err)
	}
	fmt.Println(len(input))
	c, err := NewHeap(input, false)
	if err != nil {
		panic(err)
	}
	first := (heap.Pop(c)).(*element)
	second := (heap.Pop(c)).(*element)
	third := (heap.Pop(c)).(*element)

	fmt.Println(*first, *second, *third)

	result := first.key * second.key * third.key
	fmt.Println(result)
}

func part2() {
	input, err := readInput()
	if err != nil {
		panic(err)
	}
	fmt.Println(len(input))
	c, err := NewHeap(input, true)
	if err != nil {
		panic(err)
	}
	first := (heap.Pop(c)).(*element)
	second := (heap.Pop(c)).(*element)
	third := (heap.Pop(c)).(*element)

	fmt.Println(*first, *second, *third)

	result := first.key * second.key * third.key
	fmt.Println(result)
}

func main() {
	part1()
	part2()
}
