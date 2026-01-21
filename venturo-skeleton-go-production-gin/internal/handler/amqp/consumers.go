package amqp

import (
	"context"
	"log"

	"venturo-go-skeleton/features/email_sender"
	"venturo-go-skeleton/internal/config"
	"venturo-go-skeleton/pkg/email"
)

// StartConsumers initializes and starts all AMQP consumers
// Similar to http.SetupRoutes, this handles all AMQP consumer setup
func StartConsumers(ctx context.Context, cfg *config.Config) error {
	if !cfg.RabbitMQ.Enabled {
		log.Println("RabbitMQ is disabled, skipping AMQP consumers")
		return nil
	}

	log.Println("Starting AMQP consumers...")

	// Initialize email service for worker (consumer)
	consumerEmailService := email.InitConsumerEmailService(cfg)

	// Initialize email sender feature
	emailSenderFeature := email_sender.NewEmailSenderFeature(cfg, consumerEmailService)

	// Start email consumer
	if err := emailSenderFeature.Consumer.Start(ctx); err != nil {
		return err
	}

	log.Println("All AMQP consumers started successfully")
	return nil
}
