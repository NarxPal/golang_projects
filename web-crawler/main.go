package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"

	"golang.org/x/net/html"
)

func main() {
	url := "https://github.com/NarxPal/golang_projects"
	resp, err := http.Get(url)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close() // close the main fn when everything else in main fn has ran

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}

	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		panic(err)
	}

	fmt.Println(string(body))

	findLinks(doc)
}

func findLinks(node *html.Node) {
	// fmt.Println(node.Data)

	if node.Type == html.ElementNode && node.Data == "a" {
		// grab the url from <a>
		for _, attr := range node.Attr {
			if attr.Key == "href" {
				fmt.Printf("all href val %v\n", attr.Val)
			}
		}
	}

	for child := node.FirstChild; child != nil; child = child.NextSibling {
		findLinks(child)
	}
}
