package main

import (
	"example.com/pprof-lab/internal/work"
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof"
	"os"
	"runtime"
	"sync"
	"time"
)

func main() {
	runtime.SetBlockProfileRate(1)
	runtime.SetMutexProfileFraction(1)
	mux := http.NewServeMux()
	mux.Handle("/debug/pprof/", http.DefaultServeMux)
	fn, name := work.FibFast, "FibFast(38)"
	if os.Getenv("WORK_MODE") == "slow" {
		fn, name = work.Fib, "Fib(38)"
	}
	var lock sync.Mutex
	mux.HandleFunc("/work", func(w http.ResponseWriter, r *http.Request) {
		defer work.TimeIt(name)()
		if os.Getenv("LOCK_DEMO") == "1" {
			lock.Lock()
			time.Sleep(time.Millisecond)
			lock.Unlock()
		}
		w.Header().Set("Content-Type", "text/plain")
		fmt.Fprintln(w, fn(38))
	})
	log.Println("listening on :8080, mode", name)
	log.Fatal(http.ListenAndServe(":8080", mux))
}
