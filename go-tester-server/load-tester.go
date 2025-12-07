package main

import (
	"fmt"      // Import the fmt package for formatted I/O
	"net/http" // Import the net/http package to make HTTP requests
	"sync"     // Import sync for concurrency control
	"time"     // Import time for measuring durations
)

func main() {
	url := "http://localhost:8080" // Target server URL to test
	requestCount := 100            // Total number of requests to send
	concurrency := 10              // Number of concurrent workers/goroutines

	var wg sync.WaitGroup // WaitGroup to wait for all goroutines to finish
	start := time.Now()   // Record start time

	// Channel to distribute work among goroutines
	jobs := make(chan int, requestCount)

	// Start worker goroutines
	for i := 0; i < concurrency; i++ {
		wg.Add(1) // Increment WaitGroup counter for each worker
		go func(workerID int) {
			defer wg.Done()         // Decrement WaitGroup counter when done
			for job := range jobs { // Receive jobs from the channel
				// Make an HTTP GET request to the server
				resp, err := http.Get(url)
				if err != nil {
					fmt.Printf("Worker %d: Request %d failed: %v\n", workerID, job, err)
					continue
				}
				resp.Body.Close() // Close response body to prevent resource leaks
				fmt.Printf("Worker %d: Request %d status: %s\n", workerID, job, resp.Status)
			}
		}(i)
	}

	// Send jobs (request numbers) to workers
	for i := 0; i < requestCount; i++ {
		jobs <- i // Send job index to jobs channel
	}
	close(jobs) // Close jobs channel when all jobs are sent

	wg.Wait() // Wait for all workers to finish

	elapsed := time.Since(start) // Calculate elapsed time
	fmt.Printf("Completed %d requests in %s\n", requestCount, elapsed)
}
