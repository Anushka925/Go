// Load test: fire 50 concurrent POST /send requests to reproduce the
// overspend race in Ledger.Transfer. Run with: go run ./cmd/loadtest
package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
)

const (
	url      = "http://localhost:8080/send"
	requests = 50
)

func main() {
	from := flag.String("from", "tester", "account to send money from")
	flag.Parse()
	body := fmt.Sprintf(`{"from":%q,"to":"meera","amount":100}`, *from)

	var wg sync.WaitGroup
	var success, failed atomic.Int64

	// start is a "starting gun": every goroutine waits on it,
	// then we close it so they all send at (nearly) the same instant.
	start := make(chan struct{})

	for i := 0; i < requests; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start

			resp, err := http.Post(url, "application/json", bytes.NewBufferString(body))
			if err != nil {
				failed.Add(1)
				return
			}
			io.Copy(io.Discard, resp.Body) // read the body fully so the connection is cleaned up
			resp.Body.Close()

			if resp.StatusCode == http.StatusOK {
				success.Add(1)
			} else {
				failed.Add(1)
			}
		}()
	}

	close(start) // fire!
	wg.Wait()    // wait for all 50 goroutines to finish

	fmt.Printf("success: %d\n", success.Load())
	fmt.Printf("failed:  %d\n", failed.Load())
}
