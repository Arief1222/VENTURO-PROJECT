package async

import (
	"encoding/json"
	"fmt"
	"time"

	"venturo-go-skeleton/internal/config"
	"venturo-go-skeleton/internal/domains/ports"
	"venturo-go-skeleton/pkg/queue"
)

// Adapter implements the email port by publishing to RabbitMQ
type Adapter struct {
	cfg *config.Config
}

// NewAdapter creates a new internal email adapter
func NewAdapter(cfg *config.Config) *Adapter {
	return &Adapter{
		cfg: cfg,
	}
}

// SendEmail publishes email message to RabbitMQ queue
func (a *Adapter) SendEmail(message ports.EmailMessage) (*ports.EmailResult, error) {
	// Publish to RabbitMQ
	payload, err := json.Marshal(message)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal email message: %w", err)
	}

	if err := queue.PublishMessage(a.cfg.RabbitMQ.EmailQueueName, payload); err != nil {
		return nil, fmt.Errorf("failed to publish email to queue: %w", err)
	}

	// Return success result (actual sending happens async)
	return &ports.EmailResult{
		Status: "queued",
		SentAt: time.Now(),
	}, nil
}

// ValidateConnection checks if RabbitMQ is connected
func (a *Adapter) ValidateConnection() error {
	conn := queue.GetConnection()
	if conn == nil || conn.IsClosed() {
		return fmt.Errorf("RabbitMQ connection is not established")
	}
	return nil
}
