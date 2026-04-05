package clients

import (
	"context"
	"math/rand"
	"time"
)

type APIClient interface {
	ValidateRecord(ctx context.Context, accountNumber string) (bool, error)
	TransferFunds(ctx context.Context, accountNumber, mnoCode string, amount float64) (bool, error)
}

// MockAPIClient simulates the remote endpoints with some random delays and failures
type MockAPIClient struct {
	ValidationURL string
	TransferURL   string
}

func NewMockAPIClient(validationURL, transferURL string) *MockAPIClient {
	return &MockAPIClient{
		ValidationURL: validationURL,
		TransferURL:   transferURL,
	}
}

func (m *MockAPIClient) ValidateRecord(ctx context.Context, accountNumber string) (bool, error) {
	time.Sleep(time.Millisecond * time.Duration(rand.Intn(200)+50)) // simulate latency
	// return false randomly 5% of the time (simulating validation failure)
	if rand.Float32() < 0.05 {
		return false, nil
	}
	return true, nil
}

func (m *MockAPIClient) TransferFunds(ctx context.Context, accountNumber, mnoCode string, amount float64) (bool, error) {
	time.Sleep(time.Millisecond * time.Duration(rand.Intn(300)+100)) // simulate latency
	// return false randomly 5% of the time (simulating transfer failure)
	if rand.Float32() < 0.05 {
		return false, nil
	}
	return true, nil
}
