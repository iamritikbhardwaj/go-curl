package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

func main() {
	fmt.Println("Welcome to go-curl")

	if len(os.Args) < 2 {
		fmt.Println("Usage: go-curl <URL>")
	}

	url := os.Args[1]

	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("User-Agent", "GoCurl/1.0")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("There was some error fetching url: %s", err)
	}
	defer resp.Body.Close()

	_, err = io.Copy(os.Stdout, resp.Body)
	if err != nil {
		fmt.Printf("Some error occured while trying to print response: %s", err)
	}
}
