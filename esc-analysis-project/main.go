package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
)

type LogEntry struct {
	Timestamp []byte
	Level     []byte
	Message   []byte
}

func main() {
	file, err := os.Open("Apache.log")
	if err != nil {
		fmt.Println("failed to read file:", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		// "b" contain the single line in log
		b := scanner.Bytes()
		// end byte of time stamp within that line
		endByteOfTS := bytes.IndexByte(b, ']')

		// if ']' char not present indexByte would give -1
		if endByteOfTS > 1 {
			timestamp := b[1:endByteOfTS]
			fmt.Printf("timestamp : %s\n ", timestamp)
		}

		logLevelStart := b[endByteOfTS+3:]

		endOfLL := bytes.IndexByte(logLevelStart, ']')

		// if ']' char not present indexByte would give -1
		if endOfLL != -1 {
			logLevel := logLevelStart[:endOfLL]
			fmt.Printf("loglevel: %s\n", logLevel)
		}

		logMsg := logLevelStart[endOfLL+2:]
		fmt.Printf("log msg: %s\n", logMsg)

	}

	if err := scanner.Err(); err != nil {
		fmt.Println("failed to scan file:", err)
	}

}
