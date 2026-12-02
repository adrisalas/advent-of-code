package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

var moduleRoot = func() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		panic("utils: unable to locate the module root")
	}
	return filepath.Dir(filepath.Dir(file))
}()

func inputPath(year int, filename string) string {
	return filepath.Join(moduleRoot, strconv.Itoa(year), "inputs", filename)
}

func ReadFileToString(year int, filename string) string {
	content, err := os.ReadFile(inputPath(year, filename))

	if err != nil {
		panic(err)
	}

	return string(content)
}

func ReadFileToStringSlice(year int, filename string) []string {
	content := ReadFileToString(year, filename)

	return strings.Split(content, "\n")
}

func ReadFileToIntSlice(year int, filename string) []int {
	content := ReadFileToString(year, filename)

	words := strings.Fields(content)
	numbers := make([]int, 0, len(words))
	for _, word := range words {
		number, _ := strconv.Atoi(word)
		numbers = append(numbers, number)
	}

	return numbers
}

func ReadFileToIntMatrix(year int, filename string) [][]int {
	lines := ReadFileToStringSlice(year, filename)

	var matrix [][]int

	for _, line := range lines {
		words := strings.Fields(line)
		var row []int
		for _, word := range words {
			number, _ := strconv.Atoi(word)
			row = append(row, number)
		}
		matrix = append(matrix, row)
	}
	return matrix
}

func Abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// Notice this method is not efficient to remove an element
func RemoveElement[E any](slice []E, index int) []E {
	if index < 0 || index >= len(slice) {
		return slice
	}
	newSlice := make([]E, 0, len(slice)-1)
	newSlice = append(newSlice, slice[:index]...)
	newSlice = append(newSlice, slice[index+1:]...)
	return newSlice
}

func PrintTimeTook(beginning time.Time) {
	fmt.Printf("Took: %fs\n", time.Since(beginning).Seconds())
}
