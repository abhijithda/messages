package sms

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
)

const (
	StatusQueued    = "queued"
	StatusSent      = "sent"
	StatusDelivered = "delivered"
	StatusFailed    = "failed"
	StatusUnknown   = "unknown"
)

type SMS struct {
	To        string
	Text      string
	TimeStamp time.Time
}

type SMSStatus struct {
	ID         string `json:"id"`
	Status     string `json:"status"`
	RetryCount int
}

type ErrorResponse struct {
	ID      string `json:"id,omitempty"`
	Message string `json:"message"`
}

type Service struct {
	sms        map[string]SMS
	smsChan    chan string // Channel to queue SMS IDs for sending
	maxRetries int
	maxWorkers int
	statusMap  map[string]SMSStatus
	mu         sync.RWMutex
	logger     *log.Logger
}

func NewService(maxWorkers, maxRetries int, logger *log.Logger) *Service {
	if logger == nil {
		logger = log.Default()
	}
	return &Service{
		smsChan:    make(chan string, maxWorkers),
		statusMap:  make(map[string]SMSStatus),
		logger:     logger,
		maxWorkers: maxWorkers,
		maxRetries: maxRetries,
	}
}

func generateUniqueID() string {
	return uuid.New().String()
}

func (svc *Service) SendHandler(w http.ResponseWriter, r *http.Request) {
	var sms SMS
	var err error
	var statusResponse SMSStatus
	httpCode := http.StatusInternalServerError

	defer func() {
		w.Header().Set("Content-Type", "application/json")
		if err != nil {
			w.WriteHeader(httpCode)
			json.NewEncoder(w).Encode(ErrorResponse{Message: err.Error()})
		} else {
			json.NewEncoder(w).Encode(statusResponse)
		}
	}()

	if err = json.NewDecoder(r.Body).Decode(&sms); err != nil {
		err = fmt.Errorf("invalid request payload")
		httpCode = http.StatusBadRequest
		return
	}

	if sms.To == "" || sms.Text == "" {
		err = fmt.Errorf("missing 'to' or 'text' field")
		httpCode = http.StatusUnprocessableEntity
		return
	}

	id := generateUniqueID()
	svc.InitStatus(id, StatusQueued)
	svc.mu.Lock()
	if svc.sms == nil {
		svc.sms = make(map[string]SMS)
	}
	svc.sms[id] = sms
	svc.mu.Unlock()

	svc.smsChan <- id
	svc.logger.Printf("Queued SMS ID %s to %s", id, sms.To)

	statusResponse, err = svc.GetStatus(id)
	if err != nil {
		err = fmt.Errorf("failed to send SMS")
		httpCode = http.StatusInternalServerError
	}

}

func (s *Service) IncrementRetryCount(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	status, exists := s.statusMap[id]
	if !exists {
		return fmt.Errorf("SMS ID %s not found", id)
	}
	status.RetryCount++
	s.statusMap[id] = status
	s.logger.Printf("Incremented retry value for SMS ID %s to %d", id, status.RetryCount)
	return nil
}

func (s *Service) GetRetryCount(id string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if status, exists := s.statusMap[id]; exists {
		return status.RetryCount
	}
	return 0
}

func (s *Service) InitStatus(id string, status string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.statusMap[id] = SMSStatus{
		ID:     id,
		Status: status,
	}
	s.logger.Printf("Initialized status of SMS ID %s to %s", id, status)
}

func (s *Service) SetStatus(id string, status string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.statusMap[id]; !exists {
		return fmt.Errorf("SMS ID %s not found", id)
	}
	statusInfo := s.statusMap[id]
	statusInfo.Status = status
	s.statusMap[id] = statusInfo

	s.logger.Printf("Updated SMS ID %s to status %s", id, status)
	return nil
}

func (s *Service) GetStatus(id string) (SMSStatus, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	status, exists := s.statusMap[id]
	if !exists {
		return SMSStatus{}, fmt.Errorf("status of SMS ID %s not found", id)
	}
	return status, nil
}

// Start begins processing SMS messages (from the channel), and sends the messages.
func (s *Service) Start() {
	s.logger.Printf("SMS Service worker started")
	for id := range s.smsChan {
		log.Printf("Processing SMS ID %s", id)
		sms := s.sms[id]
		s.logger.Printf("Sending SMS %v to %s: %s", id, sms.To, sms.Text)
		// Simulate failure by checking if the text contains "fail", or if time is divisible by 3.
		if time.Now().Unix()%3 == 0 || sms.Text == "fail" {
			if s.GetRetryCount(id) < s.maxRetries {
				s.IncrementRetryCount(id)
				s.logger.Printf("Retrying SMS ID %s (attempt %d)", id, s.GetRetryCount(id))
				time.Sleep(1 * time.Second) // Send after 1 second.
				s.smsChan <- id
			} else {
				s.logger.Printf("Failed to send SMS ID %s after %d retries", id, s.GetRetryCount(id))
				s.SetStatus(id, StatusFailed)
			}
			continue
		}
		s.SetStatus(id, StatusSent)
	}
}

func (svc *Service) StatusHandler(w http.ResponseWriter, r *http.Request) {
	// Get SMS ID from URL path
	id := r.URL.Path[len("/status/"):]
	svc.logger.Printf("From path: %+v", id)
	// mux.Vars(r) doesn't work here, id is always empty - in testing. It requires the full mux router setup with registering handlers in test setup.
	// id = mux.Vars(r)["id"]
	// svc.logger.Printf("mux.Vars: %+v", mux.Vars(r))

	var statusResponse SMSStatus
	var err error
	httpCode := http.StatusInternalServerError

	defer func() {
		w.Header().Set("Content-Type", "application/json")
		if err != nil {
			w.WriteHeader(httpCode)
			json.NewEncoder(w).Encode(ErrorResponse{ID: id, Message: err.Error()})
		} else {
			json.NewEncoder(w).Encode(statusResponse)
		}
	}()

	svc.logger.Printf("Fetching status for SMS ID %s", id)
	if id == "" {
		err = fmt.Errorf("missing SMS ID in request")
		httpCode = http.StatusBadRequest
		return
	}
	statusResponse, err = svc.GetStatus(id)
	if err != nil {
		err = fmt.Errorf("status of SMS ID %s not found", id)
		httpCode = http.StatusNotFound
		return
	}
}

// func (svc *Service) StartService(r *mux.Router) {
// 	s := r.PathPrefix("/sms").Subrouter()
// 	s.HandleFunc("/send", svc.SendHandler).Methods("POST")
// 	s.HandleFunc("/status/{id}", svc.StatusHandler).Methods("GET")
// 	var wg sync.WaitGroup
// 	for i := 0; i < svc.maxWorkers; i++ {
// 		wg.Add(1)
// 		go func() {
// 			defer wg.Done()
// 			svc.Start()
// 		}()
// 	}
// 	// wg.Wait()
// }
