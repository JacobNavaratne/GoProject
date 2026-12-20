package main

import (
	"fmt"
	"net/http"
	"sync"
)

func check(url string) {
	resp, err := http.Get(url)
	if err != nil {
		fmt.Println(url, "-> DOWN:", err)
		return
	}
	fmt.Println(url, "-> STATUS:", resp.StatusCode)
	resp.Body.Close()
}

func main() {
	urls := []string{
		"https://example.com",
		"https://httpbin.org/status/500",
		"https://example.com/nope",
		"https://this-does-not-exist.invalid",
	}
	var wg sync.WaitGroup
	for _, url := range urls {
		go func check(url string, wg *sync.WaitGroup){
			defer.wg.Done()
			go check(url, &wg)
		}
		wg.Wait()
	}
}
