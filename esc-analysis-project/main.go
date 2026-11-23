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

func parseLogLines(b []byte, entry *LogEntry) bool {
	// end byte of time stamp within that line
	endByteOfTS := bytes.IndexByte(b, ']')

	// check if there is any log line which has less than expected index or has (end byte of time stamp + 3) greater than length of log line
	if endByteOfTS <= 1 || endByteOfTS+3 >= len(b) {
		return false // skip malformed log line
	}

	entry.Timestamp = b[1:endByteOfTS]

	logLevelStart := b[endByteOfTS+3:]

	// check if there is any log line which has less than expected index or has (end loglevel + 3) greater than length of log line
	endOfLL := bytes.IndexByte(logLevelStart, ']')

	// here, endOfLL starts from loglevel letter(for eg. for log [error], it would start from "e") and not the '[' sq bracket. hence endOfLL == -1 and not <= 1
	if endOfLL == -1 || endOfLL+2 > len(logLevelStart) {
		return false // skip malformed log line
	}
	entry.Level = logLevelStart[:endOfLL]
	entry.Message = logLevelStart[endOfLL+2:]
	return true
}

func main() {
	file, err := os.Open("Apache.log")
	if err != nil {
		fmt.Println("failed to read file:", err)
		return
	}
	defer file.Close()

	buf := make([]byte, 64*1024) // fixed size 64kb
	scanner := bufio.NewScanner(file)
	scanner.Buffer(buf, len(buf))

	var entry LogEntry

	for scanner.Scan() {
		// "b" contain the single line in log
		b := scanner.Bytes()
		if !parseLogLines(b, &entry) {
			continue
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("failed to scan file:", err)
	}

}
