// Package main is a tiny mock webhook receiver used for local end-to-end
// testing of Cove delivery. It is intentionally simple: it logs every
// request (method, path, headers, body) and replies with a configurable
// status code after an optional delay, so retries, backoff, timeouts and
// dead-lettering can be exercised without a real consumer.
//
// Run with: go run ./mocks/receiver
// Configure via query params on the endpoint URL or env vars:
//
//	PORT=9090 (default 9090)
//	Receiver URL example: http://host.docker.internal:9090/?status=500&delay=2s
package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()

		status := 200
		if v := q.Get("status"); v != "" {
			if n, err := strconv.Atoi(v); err == nil {
				status = n
			}
		}

		if d := q.Get("delay"); d != "" {
			if dur, err := time.ParseDuration(d); err == nil {
				time.Sleep(dur)
			}
		}

		body, _ := io.ReadAll(io.LimitReader(r.Body, 64<<10))
		fmt.Printf("---- %s %s (replying %d) ----\n", r.Method, r.URL.RequestURI(), status)
		for k, vs := range r.Header {
			for _, v := range vs {
				fmt.Printf("  %s: %s\n", k, v)
			}
		}
		if len(body) > 0 {
			fmt.Printf("  body: %s\n", string(body))
		}

		w.WriteHeader(status)
		_, _ = w.Write([]byte(fmt.Sprintf("receiver: %d\n", status)))
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "9090"
	}
	addr := ":" + port
	fmt.Printf("mock receiver listening on %s\n", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
