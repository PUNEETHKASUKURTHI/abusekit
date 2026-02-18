package engine

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

func FireRaceCondition(client *http.Client, req *http.Request, concurrency int) {
	var wg sync.WaitGroup
	startSignal := make(chan struct{})

	fmt.Printf("[*] Queuing %d concurrent requests to %s...\n", concurrency, req.URL.String())

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			<-startSignal

			reqClone := req.Clone(req.Context())
			resp, err := client.Do(reqClone)
			if err != nil {
				fmt.Printf("[-] Worker %d failed: %v\n", workerID, err)
				return
			}
			defer resp.Body.Close()

			fmt.Printf("[+] Worker %d returned status: %d\n", workerID, resp.StatusCode)
		}(i)
	}

	time.Sleep(500 * time.Millisecond)
	fmt.Println("[!] FIRING RACE CONDITION NOW")
	close(startSignal)
	wg.Wait()
	fmt.Println("[+] Race condition simulation complete.")
}
