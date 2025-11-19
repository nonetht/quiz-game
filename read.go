package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"log"
	"os"
)

const destination = "problems.csv"
const timeLimit = 30

// readCsvFile 就是返回一个二维数组，有些浪费内存空间了。
func readCsvFile(filePath string) [][]string {
	csvFileName := flag.String("csv", "problems.csv", "a csv file in the format of "+
		"question, answer")
	flag.Parse()

	file, err := os.Open(*csvFileName)
	if err != nil {
		exit(fmt.Sprintf("Failed to open csv file: %s", *csvFileName))
	}
	r := csv.NewReader(file)
}

func exit(msg string) {
	fmt.Println(msg)
	os.Exit(1)
}
