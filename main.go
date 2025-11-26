package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

const executionInterval = 5

var (
	address = []string{
		"https://www.cloudflarestatus.com/api/v2/status.json",
	}
	responses []Response
	mu        sync.Mutex
)

type Page struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	URL       string    `json:"url"`
	TimeZone  string    `json:"time_zone"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Status struct {
	Indicator   string `json:"indicator"`
	Description string `json:"description"`
}

type Response struct {
	Page          Page   `json:"page"`
	Status        Status `json:"status"`
	Address       string
	NextExecution time.Time
	HasError      bool
}

func download(url string) (Response, error) {
	var r Response

	client := http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return r, err
	}
	defer resp.Body.Close()

	err = json.NewDecoder(resp.Body).Decode(&r)
	if err != nil {
		return r, err
	}

	r.Address = url
	return r, nil
}

func replaceResponseRemoveAdd(address string, newResponse Response) {
	mu.Lock()
	defer mu.Unlock()

	for i, r := range responses {
		if r.Address == address {
			responses[i] = newResponse
			return
		}
	}
	responses = append(responses, newResponse)
}

func init() {

	for _, url := range address {
		r := Response{Address: url, HasError: false}
		replaceResponseRemoveAdd(url, r)
	}

}

func notify(resp Response) {
	fmt.Printf("Notification - Page: %s, Status: %s, Description: %s\n", resp.Page.Name, resp.Status.Indicator, resp.Status.Description)
}

func main() {
	fmt.Println("Starting execution...")

	interval := executionInterval * time.Minute
	done := make(chan bool)

	executeTask()

	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				executeTask()
			case <-done:
				fmt.Println("Stopping execution...")
				return
			}
		}
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig

	done <- true
	fmt.Println("Program finished.")

}

func executeTask() {
	fmt.Println("Executing task at:", time.Now().Format(time.RFC3339))

	var wg sync.WaitGroup
	mu.Lock()
	currentResponses := make([]Response, len(responses))
	copy(currentResponses, responses)
	mu.Unlock()

	for _, response := range currentResponses {
		wg.Add(1)
		go func(respCopy Response) {
			defer wg.Done()

			if respCopy.NextExecution.After(time.Now()) {
				return
			}

			newResp, err := download(respCopy.Address)
			if err != nil {
				fmt.Printf("|- Error: %s\n", err)
				return
			}

			if newResp.Status.Indicator != respCopy.Status.Indicator {
				hasError := newResp.Status.Indicator != "none"

				if hasError && !respCopy.HasError {
					// Novo erro detectado
					newResp.NextExecution = time.Now().Add(5 * time.Minute)
					newResp.HasError = true
					notify(newResp)
					fmt.Printf("|- Page.Name: %s Error notified!\n", newResp.Page.Name)
				} else {
					// Situação voltou ao normal ou continua sem erro
					if respCopy.HasError {
						newResp.HasError = false
						newResp.Status.Indicator = "healthy"
						notify(newResp)
					}
					newResp.NextExecution = time.Now().Add(30 * time.Minute)
					fmt.Printf("|- Page.Name: %s Ok!\n", newResp.Page.Name)
				}
			}

			replaceResponseRemoveAdd(respCopy.Address, newResp)
		}(response)
	}

	wg.Wait()
	fmt.Println("Status checked successfully.")
}
