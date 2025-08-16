package _promised_http_example

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"testing"

	"github.com/wAIfu-DEV/promised"
	promised_http "github.com/wAIfu-DEV/promised-http"
)

func errPanic(err error) {
	if err != nil {
		log.Fatal("Error:", err)
	}
}

func TestExample(t *testing.T) {
	// Create promisified client
	client := &promised_http.Client{}

	// Create a request like you usually would with the http module
	url := "http://www.google.com"
	req, err := http.NewRequest("GET", url, nil)
	errPanic(err)

	// Instead of being blocking, uses the promise system to easily make async
	// HTTP requests.
	respPromise := client.Do(req)

	// Promises are non blocking by default until call to Await
	// Do whatever you want here, heck you can even start another request

	// You can check if a promise is finished by using promise.IsFinished()
	for !respPromise.IsFinished() {
		// Here we just wait 100ms
		// equivalent to JS's `await new Promise((resolve) => setTimeout(resolve, 100))`
		promised.TimeoutPromise[int](100).Await()
		fmt.Println("Waited...")
	}

	// Get response immediatly if available or block until it is
	resp, err := respPromise.Await()
	errPanic(err)

	body, err := io.ReadAll(resp.Body)
	errPanic(err)

	fmt.Println("Response:", string(body))
}
