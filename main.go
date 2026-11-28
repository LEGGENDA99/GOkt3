package main

import (
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

var numbers = []int{2, 4, 6, 8, 10}

// 1. Конкурентное вычисление квадратов элементов массива.
func concurrentSquares() []int {
	result := make([]int, len(numbers))
	var wg sync.WaitGroup
	for i, number := range numbers {
		wg.Add(1)
		go func(i, number int) {
			defer wg.Done()
			result[i] = number * number
		}(i, number)
	}
	wg.Wait()
	return result
}

// 2. Конкурентное вычисление суммы квадратов.
func concurrentSquareSum() int {
	var sum int
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, number := range numbers {
		wg.Add(1)
		go func(number int) {
			defer wg.Done()
			mu.Lock()
			sum += number * number
			mu.Unlock()
		}(number)
	}
	wg.Wait()
	return sum
}

// 3. Конкурентная запись в map с защитой мьютексом.
func concurrentMap() map[int]int {
	result := make(map[int]int)
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, number := range numbers {
		wg.Add(1)
		go func(number int) {
			defer wg.Done()
			mu.Lock()
			result[number] = number * number
			mu.Unlock()
		}(number)
	}
	wg.Wait()
	return result
}

// 4. Потокобезопасный счетчик.
type Counter struct {
	mu    sync.Mutex
	value int
}

func (c *Counter) Increment() {
	c.mu.Lock()
	c.value++
	c.mu.Unlock()
}

func (c *Counter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.value
}

func concurrentCounter() int {
	const goroutines = 100
	const incrementsPerGoroutine = 1000
	var counter Counter
	var wg sync.WaitGroup
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < incrementsPerGoroutine; j++ {
				counter.Increment()
			}
		}()
	}
	wg.Wait()
	return counter.Value()
}

// 5. Фиксированное число рабочих goroutine для обработки изображений.
func printImageTags(files []string) {
	workers := runtime.NumCPU()
	if workers < 1 {
		workers = 1
	}
	jobs := make(chan string)
	var wg sync.WaitGroup
	var outputMu sync.Mutex

	worker := func() {
		defer wg.Done()
		for filename := range jobs {
			file, err := os.Open(filename)
			if err != nil {
				continue
			}
			img, _, err := image.Decode(file)
			file.Close()
			if err != nil {
				continue
			}
			name := filepath.Base(filename)
			bounds := img.Bounds()
			line := fmt.Sprintf("<img src=\"%s\" width=\"%d\" height=\"%d\" />\n", name, bounds.Dx(), bounds.Dy())
			outputMu.Lock()
			fmt.Print(line)
			outputMu.Unlock()
		}
	}

	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go worker()
	}
	for _, filename := range files {
		jobs <- filename
	}
	close(jobs)
	wg.Wait()
}

func main() {
	fmt.Println("1. Квадраты:", concurrentSquares())
	fmt.Println("2. Сумма квадратов:", concurrentSquareSum())
	fmt.Println("3. Конкурентная map:", concurrentMap())
	fmt.Println("4. Итоговое значение счетчика:", concurrentCounter())

	if len(os.Args) > 1 {
		var imageFiles []string
		for _, filename := range os.Args[1:] {
			if strings.TrimSpace(filename) != "" {
				imageFiles = append(imageFiles, filename)
			}
		}
		printImageTags(imageFiles)
	}
}
