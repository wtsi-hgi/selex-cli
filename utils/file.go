package utils

import (
	"bufio"
	"errors"
	"os"
)

func FileExists(path string) bool {
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return false
	}
	return true
}

func CountLines(path string) (int, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	count := 0
	for scanner.Scan() {
		count++
	}
	return count, nil
}

func WriteFile(path string, data string) {
	file, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	writer := bufio.NewWriter(file)
	defer writer.Flush()
	_, err = writer.Write([]byte(data))
	if err != nil {
		panic(err)
	}
}

func DeleteFile(path string) {
	err := os.Remove(path)
	if err != nil {
		panic(err)
	}
}
