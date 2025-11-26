package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const executionInterval = 5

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

func main() {
	fmt.Println("Iniciando execução...")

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
				fmt.Println("Parando execução...")
				return
			}
		}
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig

	done <- true
	fmt.Println("Programa finalizado.")

}

func executeTask() {
	fmt.Println("Executando tarefa...")
	// Lógica da tarefa aqui
}
