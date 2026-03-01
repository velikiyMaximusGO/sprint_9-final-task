package main

import (
	"errors"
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

	if size < 1 {
		return nil
	}

	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	slc := make([]int, 0, size)

	for i := 0; i < size; i++ {
		slc = append(slc, r.Int())
	}
	return slc
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}
	if len(data) == 1 {
		return data[0]
	}
	max := data[0]
	for _, value := range data {
		if max < value {
			max = value
		}
	}
	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}
	if len(data) == 1 {
		return data[0]
	}
	if len(data) <= 8 {
		return maximum(data)
	}

	var wg sync.WaitGroup
	maxNumFromChunks := make([]int, CHUNKS)
	chunkSize := (len(data) + CHUNKS - 1) / CHUNKS

	for i := 0; i < CHUNKS; i++ {
		start := i * chunkSize
		end := start + chunkSize

		if start >= len(data) {
			break
		}

		if end > len(data) {
			end = len(data)
		}

		chunk := data[start:end]

		wg.Add(1)

		go func(j int, ch []int) {
			defer wg.Done()
			maxNumFromChunks[j] = maximum(ch)
		}(i, chunk)
	}

	wg.Wait()

	return maximum(maxNumFromChunks)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	slice := generateRandomElements(SIZE)

	if slice == nil {
		errors.New("the size cannot be less than 1")
		return
	}

	fmt.Println("Ищем максимальное значение в один поток")

	start := time.Now()

	max := maximum(slice)

	if max == 0 {
		errors.New("the slice length cannot be zero")
		return
	}

	elapsed := time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)

	start = time.Now()

	max = maxChunks(slice)

	elapsed = time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
