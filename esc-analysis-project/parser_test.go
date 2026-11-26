package main

import "testing"

func BenchmarkParseLogLines(b *testing.B) {
	logLine := []byte("[Thu Jun 09 06:07:05 2005] [notice] LDAP: SSL support unavailable")
	var entry LogEntry
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		parseLogLines(logLine, &entry)
	}

}
