package main

import (
	"fmt"
	"net/http"
	"time"
)

func checkWebsites(url string) {
	start := time.Now()

	resp, err := http.Get(url)

	if err != nil {
		fmt.Printf("%s website is Down: %v\n", url, err)
		return
	}

	defer resp.Body.Close()
	elapsed := time.Since(start)

	fmt.Printf("%s returned status code %d in %v \n", url, resp.StatusCode, elapsed)
}

func main() {
	websites := []string{
		"https://google.com",
		"https://github.com",
		"https://go.dev",
	}

	for _, website := range websites {
		go checkWebsites(website)
	}

	time.Sleep(5 * time.Second)
}
