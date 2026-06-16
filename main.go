package main

/*
- load csv file
- keep track of how many answers are correct
- ask the user questions immediately after
- the csv file should default to problems.csv but should be customizable via a flag
	- col1 is question, col2 is answer


*/

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strings"
)

func openCsvFile(filename string) ([]byte, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("Error opening file: %v", err)
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		return nil, fmt.Errorf("Error reading file: %v", err)
	}
	return data, nil
}

func main() {
	data, err := openCsvFile("short-problems.csv")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	r := csv.NewReader(strings.NewReader(string(data)))

	records, err := r.ReadAll()
	if err != nil {
		fmt.Println("Error reading csv:", err)
		return
	}

	correct := 0
	for _, record := range records {
		fmt.Printf("Question: %s\n", record[0])
		var answer string
		fmt.Scanln(&answer)
		if strings.TrimSpace(answer) == strings.TrimSpace(record[1]) {
			correct++
		} else {
			fmt.Printf("Wrong! The correct answer is %s\n", record[1])
		}
	}
	fmt.Printf("You got %d out of %d questions correct!\n", correct, len(records))
}
