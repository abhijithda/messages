package sms_test

import (
	"fmt"
	"log"
	"os"
	"testing"

	"github.com/abhijithda/messages/sms"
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

func TestService_GetStatus(t *testing.T) {

	tests := []struct {
		name string // description of this test case

		// Named input parameters for target function.
		id      string
		want    sms.SMSStatus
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
			want: sms.SMSStatus{
				ID:         "existent",
				Status:     "sent",
				RetryCount: 2,
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := sms.NewService(5, 3, initLogger("sms_test.log"))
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
