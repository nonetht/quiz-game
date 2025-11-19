package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"
)

const destination = "problems.csv"

// readCsvFile 就是返回一个二维数组，有些浪费内存空间了。
func readCsvFile(filePath string) [][]string {
	f, err := os.Open(filePath)
	if err != nil {
		log.Fatal("Unable to read file: "+filePath, err)
	}
	defer f.Close()

	csvReader := csv.NewReader(f)
	records, err := csvReader.ReadAll()
	if err != nil {
		log.Fatal("Unable to read file: "+filePath, err)
	}
	return records
}

func main() {
	records := readCsvFile(destination)
	correctCount := 0
	// 这里不需要判断 EOF，因为长度 records 的长度是固定的。
	for _, record := range records {
		quiz, answer := record[0], record[1]
		fmt.Printf("what %s, sir? ", quiz)
		//userInput :=
		var userAnswer string
		_, err := fmt.Scanln(&userAnswer)
		if err != nil {
			log.Fatal(err)
		}
		if userAnswer == answer {
			correctCount++
		}
	}
	fmt.Printf("You have answered %d questions", correctCount)
}
