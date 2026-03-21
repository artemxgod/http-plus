package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
)

func Get(address string) {
	resp, err := http.Get(address)
	if err != nil {
		log.Fatal(err)
	}

	// if not closed the connection pool will get full and resources will leak
	defer resp.Body.Close()

	// resp.Status - HTTP status text ("200 OK")
	// resp.StatusCode - HTTP status code as int (200)
	fmt.Printf("Response status: %s (%d)\n", resp.Status, resp.StatusCode)

	fmt.Println("~~~~~Resp headers~~~~~")
	for key, value := range resp.Header {
		fmt.Printf("%s: %s\n", key, value)
	}

	// io.ReadAll() - Reads entire response body into memory
	// Returns: ([]byte, error)
	// Warning: For large bodies, use io.Copy or streaming instead
	body := new(bytes.Buffer)
	_, err = io.Copy(body, resp.Body)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("~~~~~Resp body~~~~~")
	fmt.Println(body.String())

	fmt.Println("~~~ Metadata ~~~")
	fmt.Printf("Content Length: %d bytes\n", resp.ContentLength) // -1 if unknown
	fmt.Printf("Protocol: %s\n", resp.Proto)                     // e.g., "HTTP/2.0"
	fmt.Printf("TLS Version: %v\n", resp.TLS != nil)             // Whether TLS was used
}

func PostForm(adress string) {
	formData := url.Values{}
	formData.Add("name", "John")
	formData.Add("age", "20")

	// http.PostForm() - Simplified POST with form data
	// Automatically sets Content-Type: application/x-www-form-urlencoded
	resp, err := http.PostForm(adress, formData)
	if err != nil {
		log.Fatal(err)
	}

	defer resp.Body.Close()

	fmt.Println("Status:", resp.Status)

	body := new(bytes.Buffer)
	_, err = io.Copy(body, resp.Body)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("```HEADERS```")
	for key, value := range resp.Header {
		fmt.Printf("%v: %v\n", key, value)
	}

	fmt.Println("```BODY```")
	fmt.Println(body.String())

	type user struct {
		Name string `json:"name"`
		Age  string `json:"age"`
	}

	type tmp struct {
		Form user `json:"form"`
	}

	parsedResp := new(tmp)

	if err := json.NewDecoder(body).Decode(parsedResp); err != nil {
		log.Fatal(err)
	}
	fmt.Println(parsedResp.Form.Name, parsedResp.Form.Age)

}
