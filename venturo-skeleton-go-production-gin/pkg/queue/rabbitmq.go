package queue

import (
	"fmt"
	"log"
	"time"

	"venturo-go-skeleton/internal/config"

	amqp "github.com/rabbitmq/amqp091-go"
)

var (
	connection *amqp.Connection
	channel    *amqp.Channel
)

// InitRabbitMQ initializes RabbitMQ connection
func InitRabbitMQ(cfg *config.Config) error {
	if !cfg.RabbitMQ.Enabled {
		log.Println("RabbitMQ is disabled, skipping initialization")
		return nil
	}

	var connURL string
	if cfg.RabbitMQ.URL != "" {
		connURL = cfg.RabbitMQ.URL
	} else {
		connURL = fmt.Sprintf(
			"amqp://%s:%s@%s:%d%s",
			cfg.RabbitMQ.User,
			cfg.RabbitMQ.Password,
			cfg.RabbitMQ.Host,
			cfg.RabbitMQ.Port,
			cfg.RabbitMQ.VHost,
		)
	}

	var err error
	connection, err = amqp.Dial(connURL)
	if err != nil {
		return fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	channel, err = connection.Channel()
	if err != nil {
		return fmt.Errorf("failed to open channel: %w", err)
	}

	// Declare email queue
	_, err = channel.QueueDeclare(
		cfg.RabbitMQ.EmailQueueName, // name
		true,                        // durable
		false,                       // delete when unused
		false,                       // exclusive
		false,                       // no-wait
		nil,                         // arguments
	)
	if err != nil {
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	log.Printf("RabbitMQ connected successfully. Queue: %s", cfg.RabbitMQ.EmailQueueName)
	return nil
}

// GetChannel returns the RabbitMQ channel
func GetChannel() *amqp.Channel {
	return channel
}

// GetConnection returns the RabbitMQ connection
func GetConnection() *amqp.Connection {
	return connection
}

// CloseRabbitMQ closes RabbitMQ connection
func CloseRabbitMQ() error {
	if channel != nil {
		if err := channel.Close(); err != nil {
			return err
		}
	}
	if connection != nil {
		if err := connection.Close(); err != nil {
			return err
		}
	}
	return nil
}

// PublishMessage publishes a message to a queue
func PublishMessage(queueName string, body []byte) error {
	if channel == nil {
		return fmt.Errorf("RabbitMQ channel is not initialized")
	}

	return channel.Publish(
		"",        // exchange
		queueName, // routing key (queue name)
		false,     // mandatory
		false,     // immediate
		amqp.Publishing{
			DeliveryMode: amqp.Persistent,
			ContentType:  "application/json",
			Body:         body,
			Timestamp:    time.Now(),
		},
	)
}

// ConsumeMessages consumes messages from a queue
func ConsumeMessages(queueName string) (<-chan amqp.Delivery, error) {
	if channel == nil {
		return nil, fmt.Errorf("RabbitMQ channel is not initialized")
	}

	msgs, err := channel.Consume(
		queueName, // queue
		"",        // consumer
		false,     // auto-ack (we'll manually ack)
		false,     // exclusive
		false,     // no-local
		false,     // no-wait
		nil,       // args
	)
	if err != nil {
		return nil, fmt.Errorf("failed to register consumer: %w", err)
	}

	return msgs, nil
}
