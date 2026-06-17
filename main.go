package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"io"
	"math/rand"
	"os"
	"strings"
	"time"
)

// openCsvFile opens a local CSV file and returns its contents as a byte slice.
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
	filename := flag.String("file", "problems.csv", "CSV file containing questions and answers")
	timer := flag.Int("timer", 3, "Time limit for the quiz in seconds")
	randomize := flag.Bool("randomize", false, "Randomize the order of questions")
	flag.Parse()
	println("Using file: %s", *filename, " with a timer of %d seconds", *timer, " and randomize set to ", *randomize)

	data, err := openCsvFile(*filename)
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

	if *randomize {
		// Shuffle the records
		for i := range records {
			j := rand.Intn(i + 1)
			records[i], records[j] = records[j], records[i]
		}
	}

	timeout := make(chan bool)
	go func() {
		time.Sleep(time.Duration(*timer) * time.Second)
		timeout <- true
	}()

	correct := 0
	for _, record := range records {
		select {
		case <-timeout:
			fmt.Println("Time's up!")
			fmt.Printf("You got %d out of %d questions correct!\n", correct, len(records))
			os.Exit(1)
		default:
			// continue with the quiz
			fmt.Printf("Question: %s\n", record[0])
			var answer string
			fmt.Scanln(&answer)
			if strings.TrimSpace(answer) == strings.TrimSpace(record[1]) {
				correct++
			} else {
				fmt.Printf("Wrong! The correct answer is %s\n", record[1])
			}
		}
	}
}
