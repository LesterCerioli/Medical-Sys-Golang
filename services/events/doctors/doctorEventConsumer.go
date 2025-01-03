package doctors

import (
	"context"
	"encoding/json"
	"log"
	"time"

	contracts "medical-sas-api/services/contracts/wfs"

	"github.com/google/uuid"
	"github.com/streadway/amqp"
)

type DoctorEventConsumer struct {
	DoctorWorkflowService contracts.DoctorWorkflowServiceContract
	Channel               contracts.ChannelInterface
	QueueName             string
	Timeout               time.Duration
}

func (c *DoctorEventConsumer) ListenForDoctorCreated() {
	log.Println("Initializing consumer for doctor.created events...")

	msgs, err := c.Channel.Consume(
		c.QueueName,
		"",
		true,  // Auto-acknowledge
		false, // Exclusive
		false, // No-local
		false, // No-wait
		nil,   // Additional arguments
	)
	if err != nil {
		log.Fatalf("Failed to register consumer for doctor.created: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), c.Timeout)
	defer cancel()

	go func() {
		c.handleMessagesWithTimeout(ctx, msgs, func(d amqp.Delivery) error {
			var event struct {
				ID       uuid.UUID `json:"id"`
				FullName string    `json:"name"`
			}
			if err := json.Unmarshal(d.Body, &event); err != nil {
				log.Printf("Failed to unmarshal doctor.created message: %v", err)
				return err
			}

			log.Printf("Processing doctor.created event for ID: %v, FullName: %v", event.ID, event.FullName)
			return c.DoctorWorkflowService.HandleDoctorCreated(event.ID, event.FullName)
		})
	}()

	log.Println("Listening for doctor.created events...")
	<-ctx.Done()

	if ctx.Err() == context.DeadlineExceeded {
		log.Println("Stopped listening for doctor.created: timeout exceeded")
	} else {
		log.Println("Stopped listening for doctor.created: context cancelled")
	}
}

func (c *DoctorEventConsumer) ListenForDoctorUpdated() {
	log.Println("Initializing consumer for doctor.updated events...")

	msgs, err := c.Channel.Consume(
		c.QueueName,
		"",
		true,  // Auto-acknowledge
		false, // Exclusive
		false, // No-local
		false, // No-wait
		nil,   // Additional arguments
	)
	if err != nil {
		log.Fatalf("Failed to register consumer for doctor.updated: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), c.Timeout)
	defer cancel()

	go func() {
		c.handleMessagesWithTimeout(ctx, msgs, func(d amqp.Delivery) error {
			var event struct {
				ID            uuid.UUID              `json:"id"`
				UpdatedFields map[string]interface{} `json:"fields"`
			}
			if err := json.Unmarshal(d.Body, &event); err != nil {
				log.Printf("Failed to unmarshal doctor.updated message: %v", err)
				return err
			}

			log.Printf("Processing doctor.updated event for ID: %v, Fields: %v", event.ID, event.UpdatedFields)
			return c.DoctorWorkflowService.HandleDoctorUpdated(event.ID, event.UpdatedFields)
		})
	}()

	log.Println("Listening for doctor.updated events...")
	<-ctx.Done()

	if ctx.Err() == context.DeadlineExceeded {
		log.Println("Stopped listening for doctor.updated: timeout exceeded")
	} else {
		log.Println("Stopped listening for doctor.updated: context cancelled")
	}
}

func (c *DoctorEventConsumer) handleMessagesWithTimeout(ctx context.Context, msgs <-chan amqp.Delivery, handler func(d amqp.Delivery) error) {
	for {
		select {
		case <-ctx.Done():
			log.Println("Context done. Exiting message handler.")
			return
		case d, ok := <-msgs:
			if !ok {
				log.Println("Message channel closed. Exiting message handler.")
				return
			}
			if err := handler(d); err != nil {
				log.Printf("Failed to process message: %v", err)
			}
		}
	}
}
