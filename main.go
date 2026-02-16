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
	// ваш код здесь
	if size <= 0 {
		return nil
	}

	numbers := make([]int, size)

	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := 0; i < size; i++ {
		numbers[i] = r.Intn(1_000_000_000) + 1
	}

	return numbers
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		return 0
	}

	maxValue := data[0]
	for _, i := range data {
		if i > maxValue {
			maxValue = i
		}
	}

	return maxValue
}

var wg sync.WaitGroup

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		return 0
	}

	chunk := CHUNKS
	if len(data) < CHUNKS {
		chunk = len(data)
	}

	chunkSize := (len(data) + chunk - 1) / chunk

	allMax := make([]int, chunk)

	var wg sync.WaitGroup
	wg.Add(chunk)

	for index := 0; index < chunk; index++ {
		start := index * chunkSize
		if start > len(data) {
			wg.Done()
			continue
		}
		end := start + chunkSize
		if end > len(data) {
			end = len(data)
		}

		part := data[start:end]
		i := index

		go func(slicePart []int, pos int) {
			defer wg.Done()
			allMax[pos] = maximum(slicePart)
		}(part, i)
	}

	wg.Wait()
	return maximum(allMax)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	// ваш код здесь
	data := generateRandomElements(SIZE)
	if len(data) == 0 {
		fmt.Println("Слайс пустой, искать максимум нечего.")
		return
	}

	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь
	start := time.Now()
	max := maximum(data)
	elapsed := time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	// ваш код здесь
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
