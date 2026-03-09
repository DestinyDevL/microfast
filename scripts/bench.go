//go:build ignore
// +build ignore

// bench.go is a simple concurrent HTTP load generator for microfast.
// Run while the server is already started:
//
//	go run scripts/bench.go
//
// Environment variables:
//
//	BENCH_URL     Base URL of the server (default: http://localhost:8080)
//	BENCH_REQS    Total requests to send      (default: 100000)
//	BENCH_CONCUR  Number of concurrent goroutines (default: 200)
package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}

func main() {
	flag.Parse()

	baseURL := os.Getenv("BENCH_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}
	totalReqs := getEnvInt("BENCH_REQS", 100000)
	concur := getEnvInt("BENCH_CONCUR", 200)

	paths := []string{"/", "/healthz", "/api/echo?msg=bench"}

	fmt.Printf("microfast bench — url=%s  requests=%d  concurrency=%d\n\n",
		baseURL, totalReqs, concur)

	client := &http.Client{Timeout: 5 * time.Second}

	var (
		success atomic.Int64
		fail    atomic.Int64
		wg      sync.WaitGroup
	)

	work := make(chan string, totalReqs)
	for i := 0; i < totalReqs; i++ {
		work <- baseURL + paths[i%len(paths)]
	}
	close(work)

	start := time.Now()
	for i := 0; i < concur; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for url := range work {
				resp, err := client.Get(url)
				if err != nil {
					fail.Add(1)
					continue
				}
				resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					success.Add(1)
				} else {
					fail.Add(1)
				}
			}
		}()
	}
	wg.Wait()

	elapsed := time.Since(start)
	total := success.Load() + fail.Load()
	qps := float64(total) / elapsed.Seconds()

	fmt.Printf("Results:\n")
	fmt.Printf("  Duration  : %v\n", elapsed.Round(time.Millisecond))
	fmt.Printf("  Total     : %d\n", total)
	fmt.Printf("  Success   : %d\n", success.Load())
	fmt.Printf("  Failed    : %d\n", fail.Load())
	fmt.Printf("  QPS       : %.0f req/s\n", qps)
}
