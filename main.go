package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	// handling edge cases
	if size <= 0 {
		return nil
	}

	// creating a slice of a given size
	result := make([]int, size)

	// filling a slice with random numbers
	for i := 0; i < size; i++ {
		result[i] = rand.Int()
	}

	return result
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	// initialize the maximum with the first element
	max := data[0]

	// we go through the remaining elements
	for i := 1; i < len(data); i++ {
		if data[i] > max {
			max = data[i]
		}
	}

	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	// handling edge cases
	if len(data) == 0 {
		return 0
	}

	chunkSize := len(data) / CHUNKS
	if chunkSize == 0 {
		return maximum(data)
	}

	maxValues := make([]int, CHUNKS)

	var wg sync.WaitGroup

	for i := 0; i < CHUNKS; i++ {
		// we calculate the initial and final indices of the slice
		start := i * chunkSize
		end := start + chunkSize

		// adding a task to WaitGroup
		wg.Add(1)

		// run an anonymous function asynchronously
		go func(chunk []int, index int) {
			defer wg.Done()
			// we find the maximum in the slice and write it to the slice of maximums
			maxValues[index] = maximum(chunk)
		}(data[start:end], i)
	}
	wg.Wait()

	return maximum(maxValues)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)
	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max := maximum(data)
	elapsed := time.Since(start)
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоках\n", CHUNKS)
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start)
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
