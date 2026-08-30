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
	if size <= 0 {
		fmt.Println("входные данные не могут быть меньше или равны 0")
		return nil
	}
	s := rand.New(rand.NewSource(time.Now().Unix()))
	data := make([]int, size)
	for i := 0; i < size; i++ {
		data[i] = s.Int()

	}
	return data

}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 1 {
		fmt.Println("невозможно сравнить одно значение")
		return 0
	}
	if len(data) <= 0 {
		fmt.Println("входные данные не могут быть равны 0")
		return 0
	}

	firstNum := data[0]
	sameNumbers := true
	for _, v := range data {
		if v != firstNum {
			sameNumbers = false
			break
		}
	}

	if sameNumbers {
		fmt.Println("нет уникальных значений")
		return 0
	}

	maxNum := data[0]
	for i := 1; i < len(data); i++ {
		if data[i] > maxNum {
			maxNum = data[i]
		}
	}

	return maxNum

}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	// ваш код здесь
	lengthData := len(data)

	if lengthData <= 0 {
		fmt.Println("входные данные не могут быть меньше или равны 0")
		return 0
	}

	ch := make(chan []int, CHUNKS)
	chunkSize := lengthData / CHUNKS

	for i := 0; i < CHUNKS; i++ {
		start := chunkSize * i
		if start > lengthData {
			break
		}

		end := start + chunkSize
		if end > lengthData {
			end = lengthData
		}

		ch <- data[start:end]
	}

	var wg sync.WaitGroup
	maxNums := make([]int, CHUNKS)

	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			localMax := maximum(<-ch)
			maxNums[idx] = localMax

		}(i)
	}

	close(ch)
	wg.Wait()

	globalMax := maximum(maxNums)

	return globalMax
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	sequentialMax := maximum(data)
	elapsed := time.Since(start)
	microSec := elapsed.Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", sequentialMax, microSec)

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	start = time.Now()
	parallelMax := maxChunks(data)
	elapsed = time.Since(start)
	microSec = elapsed.Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", parallelMax, microSec)
}
