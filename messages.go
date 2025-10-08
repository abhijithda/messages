package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"

	"github.com/abhijithda/messages/sms"
	"github.com/gorilla/mux"
)

const (
	DefaultPort = 8080
	MaxWorkers  = 5
	MaxRetries  = 3
)

var progName = os.Args[0]
var defaultLogFile = progName + ".log"

func initLogger(logFile string) *log.Logger {
	if logFile == "" {
		logFile = defaultLogFile
	}
	file, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("Failed to open log file %s: %v", logFile, err)
	}
	log.Printf("Logging to file: %s\n", logFile)
	return log.New(file, "INFO: ", log.Ldate|log.Ltime|log.Lshortfile)
}

func startService(svc *sms.Service, port int) {
	r := mux.NewRouter()
	s := r.PathPrefix("/messages/sms").Subrouter()
	// svc.StartService(s)
	// s := r.PathPrefix("/sms").Subrouter()
	s.HandleFunc("/send", svc.SendHandler).Methods("POST")
	s.HandleFunc("/status/{id}", svc.StatusHandler).Methods("GET")

	var wg sync.WaitGroup
	for i := 0; i < MaxWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			svc.Start()
		}()
	}
	// wg.Wait()

	log.Printf("Starting server on port %d...\n", port)
	http.ListenAndServe(fmt.Sprintf(":%d", port), r)
}

func main() {
	svc := sms.NewService(MaxWorkers, MaxRetries, initLogger(defaultLogFile))

	startService(svc, DefaultPort)
}
