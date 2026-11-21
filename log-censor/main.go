package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
)

type CensorWriter struct {
	Target io.Writer
	Secret []byte
}

func (cw *CensorWriter) Write(p []byte) (int, error) {
	// replaceall takes three params (original byte(entire input data), old byte, new byte)
	cleaned := bytes.ReplaceAll(p, cw.Secret, []byte("*****"))
	_, err := cw.Target.Write(cleaned)
	return len(p), err
}

func main() {
	safeTerminal := &CensorWriter{
		Target: os.Stdout,
		Secret: []byte("21234"),
	}
	// first param of Fprintln is io.Writer interface
	fmt.Fprintln(safeTerminal, "User logged in with password: 21234")
}
