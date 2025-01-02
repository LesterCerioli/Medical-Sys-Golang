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

type DoctorEventSubscriber struct {
	DoctorWorkflowService contracts.DoctorWorkflowServiceContract
	Channel               contracts.ChannelInterface
	QueueName             string
	Timeout               time.Duration
}

func (s *DoctorEventSubscriber) ListenDoctorCreated() {
	msgs, err := s.Channel.Consume(
		s.QueueName,
		"",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatalf("Failed to register a consumer: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), s.Timeout)
	defer cancel()

	go func() {
		s.handleMessagesWithTimeout(ctx, msgs, func(d amqp.Delivery) error {
			var event struct {
				ID       uuid.UUID `json:"id"`
				FullName string    `json:"name"`
			}

			if err := json.Unmarshal(d.Body, &event); err != nil {
				return err
			}

			log.Printf("Received doctor.created event: %+v", event)
			return s.DoctorWorkflowService.HandleDoctorCreated(event.ID, event.FullName)
		})
	}()

	log.Println("Listening for doctor.created events...")
	<-ctx.Done()
	if ctx.Err() == context.DeadlineExceeded {
		log.Println("Stopped listening: timeout exceeded")
	}
}

func (s *DoctorEventSubscriber) ListenDoctorUpdated() {
	msgs, err := s.Channel.Consume(
		s.QueueName,
		"",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatalf("Failed to register a consumer: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), s.Timeout)
	defer cancel()

	go func() {
		s.handleMessagesWithTimeout(ctx, msgs, func(d amqp.Delivery) error {
			var event struct {
				ID            uuid.UUID              `json:"id"`
				UpdatedFields map[string]interface{} `json:"fields"`
			}

			if err := json.Unmarshal(d.Body, &event); err != nil {
				return err
			}

			log.Printf("Received doctor.updated event: %+v", event)
			return s.DoctorWorkflowService.HandleDoctorUpdated(event.ID, event.UpdatedFields)
		})
	}()

	log.Println("Listening for doctor.updated events...")
	<-ctx.Done()
	if ctx.Err() == context.DeadlineExceeded {
		log.Println("Stopped listening: timeout exceeded")
	}
}

func (s *DoctorEventSubscriber) handleMessagesWithTimeout(ctx context.Context, msgs <-chan amqp.Delivery, handler func(d amqp.Delivery) error) {
	for {
		select {
		case <-ctx.Done():
			return
		case d, ok := <-msgs:
			if !ok {
				return
			}
			if err := handler(d); err != nil {
				log.Printf("Failed to handle message: %v", err)
			}
		}
	}
}
