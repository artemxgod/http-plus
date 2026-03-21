package main

import (
	"log"
	"net/http"
	"sync"
)

func task1() {
	urls := []string{"https://google.com", "https://github.com"}

	wg := sync.WaitGroup{}
	result := make(chan int, 2)

	wg.Add(2)

	for _, url := range urls {
		go func() {
			getStatus(url, result)
			wg.Done()
		}()
	}

	wg.Wait()
	close(result)
	for status := range result {
		log.Println(status)
	}
}

func getStatus(url string, res chan<- int) {
	resp, err := http.Get(url)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	res <- resp.StatusCode
}
