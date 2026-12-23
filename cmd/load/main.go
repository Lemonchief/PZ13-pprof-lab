package main

import (
	"encoding/json"
	"flag"
	"io"
	"net/http"
	"os"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	url := flag.String("url", "http://localhost:8080/work", "URL")
	count := flag.Int("n", 200, "requests")
	concurrency := flag.Int("c", 8, "concurrency")
	duration := flag.Duration("duration", 0, "duration instead of n")
	flag.Parse()
	if *concurrency < 1 || *count < 1 {
		panic("invalid load options")
	}
	transport := &http.Transport{MaxIdleConnsPerHost: *concurrency}
	client := &http.Client{Transport: transport, Timeout: 30 * time.Second}
	defer transport.CloseIdleConnections()
	var next atomic.Int64
	var mu sync.Mutex
	var latencies []float64
	var errors int
	start := time.Now()
	end := start.Add(*duration)
	var wg sync.WaitGroup
	for i := 0; i < *concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				if *duration > 0 {
					if time.Now().After(end) {
						return
					}
				} else if next.Add(1) > int64(*count) {
					return
				}
				t := time.Now()
				response, e := client.Get(*url)
				failed := e != nil
				if e == nil {
					_, e = io.Copy(io.Discard, response.Body)
					response.Body.Close()
					failed = e != nil || response.StatusCode != 200
				}
				elapsed := float64(time.Since(t)) / float64(time.Millisecond)
				mu.Lock()
				latencies = append(latencies, elapsed)
				if failed {
					errors++
				}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	seconds := time.Since(start).Seconds()
	sort.Float64s(latencies)
	percentile := func(p float64) float64 {
		if len(latencies) == 0 {
			return 0
		}
		i := int(float64(len(latencies)-1) * p)
		return latencies[i]
	}
	_ = json.NewEncoder(os.Stdout).Encode(map[string]any{"requests": len(latencies), "concurrency": *concurrency, "seconds": seconds, "rps": float64(len(latencies)) / seconds, "p95_ms": percentile(.95), "p99_ms": percentile(.99), "errors": errors, "error_rate": float64(errors) / float64(len(latencies))})
}
