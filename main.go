package main

import (
	"fmt"
	"net/url"
	"os"
	"sync"
)

type config struct {
	pages              map[string]PageData
	baseUrl            *url.URL
	mu                 *sync.Mutex
	concurrencyControl chan struct{}
	wg                 *sync.WaitGroup
}

func main() {
	args := os.Args[1:]

	if len(args) < 1 {
		fmt.Println("no website provided")
		os.Exit(1)
	}
	if len(args) > 1 {
		fmt.Println("too many arguments provided")
		os.Exit(1)
	}

	url := args[0]
	fmt.Printf("starting crawl of: %s", url)
	pages := map[string]int{
		url: 1,
	}
	crawlPage(url, url, pages)

	fmt.Println("printing final results:")
	for k, v := range pages {
		fmt.Printf("%s: %v\n", k, v)
	}

	// CH2.L1
	// page, err := getHTML(*url)
	// if err != nil {
	// 	os.Exit(1)
	// }
	// fmt.Println(page)
}
