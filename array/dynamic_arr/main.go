package main

import "fmt"

// DynamicArray is a resizable array implementation
type DynamicArray struct {
	data     []int
	size     int // number of elements currently used
	capacity int // total allocated capacity
}

// NewDynamicArray creates a new dynamic array with an initial capacity
func NewDynamicArray() *DynamicArray {
	return &DynamicArray{
		data:     make([]int, 2), // start small
		size:     0,
		capacity: 2,
	}
}

// resize grows the underlying array when capacity is reached
func (d *DynamicArray) resize(newCapacity int) {
	newData := make([]int, newCapacity)
	copy(newData, d.data[:d.size])
	d.data = newData
	d.capacity = newCapacity
	fmt.Println("Resized to capacity:", newCapacity)
}

// Append adds an element to the end, growing the array if needed
func (d *DynamicArray) Append(value int) {
	if d.size == d.capacity {
		d.resize(d.capacity * 2) // double the capacity
	}
	d.data[d.size] = value
	d.size++
}

// Get retrieves the element at a given index
func (d *DynamicArray) Get(index int) (int, error) {
	if index < 0 || index >= d.size {
		return 0, fmt.Errorf("index %d out of bounds (size %d)", index, d.size)
	}
	return d.data[index], nil
}

// Set updates the element at a given index
func (d *DynamicArray) Set(index int, value int) error {
	if index < 0 || index >= d.size {
		return fmt.Errorf("index %d out of bounds (size %d)", index, d.size)
	}
	d.data[index] = value
	return nil
}

// RemoveAt removes the element at a given index, shifting others left
func (d *DynamicArray) RemoveAt(index int) error {
	if index < 0 || index >= d.size {
		return fmt.Errorf("index %d out of bounds (size %d)", index, d.size)
	}
	for i := index; i < d.size-1; i++ {
		d.data[i] = d.data[i+1]
	}
	d.size--

	// shrink if usage drops to 1/4 of capacity
	if d.size > 0 && d.size == d.capacity/4 {
		d.resize(d.capacity / 2)
	}
	return nil
}

// Size returns the number of elements currently stored
func (d *DynamicArray) Size() int {
	return d.size
}

// Capacity returns the current allocated capacity
func (d *DynamicArray) Capacity() int {
	return d.capacity
}

// Print displays the current elements
func (d *DynamicArray) Print() {
	fmt.Println(d.data[:d.size])
}

func main() {
	arr := NewDynamicArray()

	for i := 1; i <= 6; i++ {
		arr.Append(i * 10)
		arr.Print()
	}

	fmt.Println("Size:", arr.Size(), "Capacity:", arr.Capacity())

	val, _ := arr.Get(2)
	fmt.Println("Element at index 2:", val)

	arr.Set(2, 999)
	arr.Print()

	arr.RemoveAt(0)
	arr.Print()
}
