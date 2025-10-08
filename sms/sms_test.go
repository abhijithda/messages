package sms

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func initLogger(logFile string) *log.Logger {
	file, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("Failed to open log file %s: %v", logFile, err)
	}
	fmt.Printf("Logging to file: %s\n", logFile)
	log.Printf("Logging to file: %s\n", logFile)
	return log.New(file, "INFO: ", log.Ldate|log.Ltime|log.Lshortfile)
}

func TestNewService(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		maxWorkers int
		maxRetries int
		logger     *log.Logger
		want       *Service
	}{
		{
			name:       "minimal",
			maxWorkers: 1,
			maxRetries: 1,
			logger:     initLogger("sms_test.log"),
			want: &Service{
				maxWorkers: 1,
				maxRetries: 1,
			},
		},
		{
			name:       "standard",
			maxWorkers: 5,
			maxRetries: 3,
			logger:     initLogger("sms_test.log"),
			want: &Service{
				maxWorkers: 5,
				maxRetries: 3,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewService(tt.maxWorkers, tt.maxRetries, tt.logger)
			if got.maxWorkers != tt.want.maxWorkers || got.maxRetries != tt.want.maxRetries || got.logger == nil {
				t.Errorf("NewService() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestService_SendHandler(t *testing.T) {
	type args struct {
		sms SMS
	}

	tests := []struct {
		name string // description of this test case
		args args
		want string // expected status in response
	}{
		{
			name: "minimal",
			args: args{
				SMS{
					To:   "+1234567890",
					Text: "Hello, World!",
				},
			},
			want: StatusQueued,
		},
	}

	maxWorkers := 5
	maxRetries := 3
	logger := initLogger("sms_test.log")
	svc := NewService(maxWorkers, maxRetries, logger)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var jsonData []byte
			jsonData, _ = json.Marshal(tt.args.sms)
			r := httptest.NewRequest("POST", "/send", bytes.NewBuffer(jsonData))
			w := httptest.NewRecorder()
			svc.SendHandler(w, r)

			resp := w.Result()
			if resp.StatusCode != http.StatusOK {
				t.Errorf("SendHandler() status = %v, want %v", resp.StatusCode, http.StatusOK)
			}

			var statusResponse SMSStatus
			if err := json.NewDecoder(resp.Body).Decode(&statusResponse); err != nil {
				t.Errorf("SendHandler() response decode error: %v", err)
			}
			if statusResponse.ID == "" ||
				statusResponse.Status != tt.want {
				t.Errorf("SendHandler() response = %v, want ID non-empty and Status '%v'", statusResponse, tt.want)
			}
		})
	}
}

func TestService_IncrementRetryCount(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		maxWorkers int
		maxRetries int
		logger     *log.Logger
		// Named input parameters for target function.
		id      string
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewService(tt.maxWorkers, tt.maxRetries, tt.logger)
			gotErr := s.IncrementRetryCount(tt.id)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("IncrementRetryCount() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("IncrementRetryCount() succeeded unexpectedly")
			}
		})
	}
}

func TestService_GetRetryCount(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		id   string
		want int
	}{
		{
			name: "not found",
			id:   "nonexistent",
			want: 0,
		},
		{
			name: "found",
			id:   "existent",
			want: 2,
		},
	}
	maxWorkers := 5
	maxRetries := 3
	logger := initLogger("sms_test.log")
	s := NewService(maxWorkers, maxRetries, logger)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.name == "found" {
				s.InitStatus(tt.id, StatusQueued)
				for i := 0; i < tt.want; i++ {
					s.IncrementRetryCount(tt.id)
				}
			}
			got := s.GetRetryCount(tt.id)
			if got != tt.want {
				t.Errorf("GetRetryCount() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestService_InitStatus(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		maxWorkers int
		maxRetries int
		logger     *log.Logger
		// Named input parameters for target function.
		id     string
		status string
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewService(tt.maxWorkers, tt.maxRetries, tt.logger)
			s.InitStatus(tt.id, tt.status)
		})
	}
}

func TestService_SetStatus(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		maxWorkers int
		maxRetries int
		logger     *log.Logger
		// Named input parameters for target function.
		id      string
		status  string
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewService(tt.maxWorkers, tt.maxRetries, tt.logger)
			gotErr := s.SetStatus(tt.id, tt.status)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("SetStatus() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("SetStatus() succeeded unexpectedly")
			}
		})
	}
}

func TestService_GetStatus(t *testing.T) {

	tests := []struct {
		name string // description of this test case

		// Named input parameters for target function.
		id      string
		want    SMSStatus
		wantErr bool
	}{
		{
			name:    "not found",
			id:      "nonexistent",
			wantErr: true,
		},
		{
			name: "found",
			id:   "existent",
			want: SMSStatus{
				ID:         "existent",
				Status:     "sent",
				RetryCount: 2,
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewService(5, 3, initLogger("sms_test.log"))
			switch tt.name {
			case "found":
				s.InitStatus(tt.id, tt.want.Status)
				// s.SetStatus(tt.id, tt.want.Status)
				for i := 0; i < tt.want.RetryCount; i++ {
					s.IncrementRetryCount(tt.id)
				}
			}

			got, gotErr := s.GetStatus(tt.id)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("GetStatus() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("GetStatus() succeeded unexpectedly")
			}
			if got != tt.want {
				t.Errorf("GetStatus() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestService_Start(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		maxWorkers int
		maxRetries int
		logger     *log.Logger
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewService(tt.maxWorkers, tt.maxRetries, tt.logger)
			s.Start()
		})
	}
}

func TestService_StatusHandler(t *testing.T) {
	type args struct {
		sms SMS
	}

	tests := []struct {
		name string // description of this test case
		args args
		want string // expected status in response
	}{
		{
			name: "minimal",
			args: args{
				SMS{
					To:   "+1234567890",
					Text: "Hello, World!",
				},
			},
			want: StatusQueued,
		},
	}

	maxWorkers := 5
	maxRetries := 3
	logger := initLogger("sms_test.log")
	svc := NewService(maxWorkers, maxRetries, logger)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var jsonData []byte
			jsonData, _ = json.Marshal(tt.args.sms)
			r := httptest.NewRequest("POST", "/send", bytes.NewBuffer(jsonData))
			w := httptest.NewRecorder()
			svc.SendHandler(w, r)

			resp := w.Result()
			if resp.StatusCode != http.StatusOK {
				t.Errorf("SendHandler() status = %v, want %v", resp.StatusCode, http.StatusOK)
			}

			var sendResponse SMSStatus
			if err := json.NewDecoder(resp.Body).Decode(&sendResponse); err != nil {
				t.Errorf("SendHandler() response decode error: %v", err)
			}

			t.Logf("SendHandler() response: %+v", sendResponse)

			if sendResponse.ID == "" ||
				sendResponse.Status != StatusQueued {
				t.Errorf("SendHandler() response = %v, want ID non-empty and Status '%v'", sendResponse, StatusQueued)
			}

			url := fmt.Sprintf("/status/%s", sendResponse.ID)
			t.Logf("StatusHandler() URL: %s", url)
			r = httptest.NewRequest("GET", url, nil)
			w = httptest.NewRecorder()
			svc.StatusHandler(w, r)

			resp = w.Result()
			if resp.StatusCode != http.StatusOK {
				t.Errorf("StatusHandler() status = %v, want %v", resp.StatusCode, http.StatusOK)
			}

			var statusResponse SMSStatus
			if err := json.NewDecoder(resp.Body).Decode(&statusResponse); err != nil {
				t.Errorf("StatusHandler() response decode error: %v", err)
			}
			if statusResponse.ID == "" ||
				statusResponse.Status != tt.want {
				t.Errorf("StatusHandler() response = %v, want ID non-empty and Status '%v'", statusResponse, tt.want)
			}
		})
	}
}
