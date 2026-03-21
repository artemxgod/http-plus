package phase

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func requestCreation() {
	// METHOD 1: Simple GET (uses http.DefaultClient)
	resp1, err := http.Get("http://google.com")
	if err != nil {
		log.Fatal(err)
	}
	defer resp1.Body.Close()

	// METHOD 2: Simple POST
	resp2, err := http.Post("http://httpbin.org/post", "application/json",
		bytes.NewBuffer([]byte(`{"name":"John"}`)))
	if err != nil {
		log.Fatal(err)
	}
	defer resp2.Body.Close()

	// METHOD 3: Simple POST form
	resp3, err := http.PostForm("http://httpbin.org/post", url.Values{"name": {"John"}, "age": {"20"}})
	if err != nil {
		log.Fatal(err)
	}
	defer resp3.Body.Close()

	// METHOD 4: Custom Request (MOST FLEXIBLE)
	req, err := http.NewRequest("GET", "http://httpbin.org/get", nil)
	if err != nil {
		log.Fatal(err)
	}

	// Modify request
	req.Header.Set("Authorization", "Bearer token")
	req.Header.Add("X-Custom", "value")

	// Execute with default client
	resp4, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp4.Body.Close()

	// METHOD 5: Request with Context
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req = req.WithContext(ctx)

	resp5, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp5.Body.Close()
}

func inspectRequest() {
	req, _ := http.NewRequest("POST", "https://api.example.com/users?page=2",
		strings.NewReader(`{"name":"John"}`))

	// URL COMPONENTS
	fmt.Println(req.URL.String()) // Full URL
	fmt.Println(req.URL.Path)     // /users
	fmt.Println(req.URL.RawQuery) // page=2
	fmt.Println(req.URL.Query())  // map[page:[2]]

	// Request metadata
	fmt.Println(req.Method)        // POST
	fmt.Println(req.Proto)         // HTTP/1.1
	fmt.Println(req.Host)          // api.example.com
	fmt.Println(req.Header)        // map[Content-Type:[application/json]]
	fmt.Println(req.Body)          // Request body reader
	fmt.Println(req.ContentLength) // Length of body

	// Context
	fmt.Println(req.Context()) // context.Context
}
