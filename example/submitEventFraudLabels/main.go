package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/fingerprintjs/go-sdk/v8"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	_ = godotenv.Load()

	client := fingerprint.New(fingerprint.WithRegion(fingerprint.Region(os.Getenv("REGION"))), fingerprint.WithAPIKey(os.Getenv("FINGERPRINT_API_KEY")))

	// The event ID usually comes from your frontend, and the labels from your own fraud review
	req := fingerprint.LabelSubmissionEventRequest{
		EventID: os.Getenv("EVENT_ID"),
		Labels: []fingerprint.LabelSubmissionLabel{
			{Label: "non_fraud", State: true},
		},
	}

	result, httpRes, err := client.SubmitEventFraudLabels(context.Background(), req)
	if err != nil {
		if errResp, ok := fingerprint.AsErrorResponse(err); ok {
			log.Fatalf("Error: %s: %s", errResp.Error.Code, errResp.Error.Message)
		}
		log.Fatalf("Error: %s", err.Error())
	}

	fmt.Printf("HTTP status: %d\n", httpRes.StatusCode)
	fmt.Printf("Submission %s for event %s: %s\n", result.SourceID, result.EventID, result.Status)
}
