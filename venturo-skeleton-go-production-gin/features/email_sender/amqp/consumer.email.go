package amqp

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"venturo-go-skeleton/internal/config"
	"venturo-go-skeleton/internal/domains/ports"
	"venturo-go-skeleton/internal/services"
	"venturo-go-skeleton/pkg/queue"

	amqp "github.com/rabbitmq/amqp091-go"
)

// EmailConsumer handles consuming email messages from RabbitMQ
type EmailConsumer struct {
	cfg          *config.Config
	emailService *services.EmailService
}

// NewEmailConsumer creates a new email consumer
func NewEmailConsumer(cfg *config.Config, emailService *services.EmailService) *EmailConsumer {
	return &EmailConsumer{
		cfg:          cfg,
		emailService: emailService,
	}
}

// Start begins consuming messages from the email queue
func (c *EmailConsumer) Start(ctx context.Context) error {
	if !c.cfg.RabbitMQ.Enabled {
		log.Println("RabbitMQ is disabled, email consumer not started")
		return nil
	}

	msgs, err := queue.ConsumeMessages(c.cfg.RabbitMQ.EmailQueueName)
	if err != nil {
		return err
	}

	log.Printf("Email consumer started, listening on queue: %s", c.cfg.RabbitMQ.EmailQueueName)

	go func() {
		for {
			select {
			case <-ctx.Done():
				log.Println("Email consumer shutting down...")
				return
			case msg, ok := <-msgs:
				if !ok {
					log.Println("Email consumer channel closed")
					return
				}
				c.handleMessage(msg)
			}
		}
	}()

	return nil
}

// handleMessage processes a single email message
func (c *EmailConsumer) handleMessage(msg amqp.Delivery) {
	log.Printf("Received email message: %s", msg.MessageId)

	var emailMsg ports.EmailMessage
	if err := json.Unmarshal(msg.Body, &emailMsg); err != nil {
		log.Printf("Failed to unmarshal email message: %v", err)
		// Reject message and don't requeue (malformed message)
		msg.Nack(false, false)
		return
	}

	// Send email via gomail adapter
	result, err := c.emailService.SendEmail(emailMsg)
	if err != nil {
		log.Printf("Failed to send email to %s: %v", emailMsg.To.Email, err)

		// Check if we should retry
		if c.shouldRetry(msg) {
			log.Printf("Requeuing message for retry")
			msg.Nack(false, true) // Requeue the message
		} else {
			log.Printf("Max retries reached, rejecting message")
			msg.Nack(false, false) // Don't requeue
		}
		return
	}

	log.Printf("Email sent successfully to %s (MessageID: %s)", emailMsg.To.Email, result.MessageID)
	msg.Ack(false) // Acknowledge successful processing
}

// shouldRetry determines if a message should be retried
func (c *EmailConsumer) shouldRetry(msg amqp.Delivery) bool {
	// Check delivery count (if available in headers)
	if msg.Headers != nil {
		if retryCount, ok := msg.Headers["x-retry-count"].(int32); ok {
			return retryCount < 3 // Max 3 retries
		}
	}

	// Check message age
	if !msg.Timestamp.IsZero() {
		age := time.Since(msg.Timestamp)
		if age > 24*time.Hour {
			return false // Don't retry messages older than 24 hours
		}
	}

	return true // Default to retry
}
