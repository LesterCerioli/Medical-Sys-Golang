package doctors

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/streadway/amqp"
)

// EventHandler define a interface para processamento de eventos
type EventHandler interface {
	HandleDoctorCreated(id uuid.UUID, fullName string) error
	HandleDoctorUpdated(id uuid.UUID, updatedFields map[string]interface{}) error
}

// MessageConsumer define a interface para consumo de mensagens
type MessageConsumer interface {
	Consume(queue string) (<-chan amqp.Delivery, error)
	Close() error
}

// DoctorEventConsumer gerencia a consumo de eventos de médicos
type DoctorEventConsumer struct {
	handler         EventHandler
	messageConsumer MessageConsumer
	queueName       string
	timeout         time.Duration
	logger          *log.Logger
}

// NewDoctorEventConsumer cria uma nova instância do DoctorEventConsumer
func NewDoctorEventConsumer(
	handler EventHandler,
	messageConsumer MessageConsumer,
	queueName string,
	timeout time.Duration,
	logger *log.Logger,
) *DoctorEventConsumer {
	return &DoctorEventConsumer{
		handler:         handler,
		messageConsumer: messageConsumer,
		queueName:       queueName,
		timeout:         timeout,
		logger:          logger,
	}
}

// Listen inicia a escuta por eventos de criação e atualização de médicos
func (c *DoctorEventConsumer) Listen() error {
	ctx, cancel := context.WithTimeout(context.Background(), c.timeout)
	defer cancel()

	errChan := make(chan error, 2)

	go func() {
		if err := c.listenForDoctorCreated(ctx); err != nil {
			errChan <- err
		}
	}()

	go func() {
		if err := c.listenForDoctorUpdated(ctx); err != nil {
			errChan <- err
		}
	}()

	select {
	case err := <-errChan:
		return err
	case <-ctx.Done():
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			c.logger.Println("Stopped listening: timeout exceeded")
		} else {
			c.logger.Println("Stopped listening: context cancelled")
		}
		return nil
	}
}

func (c *DoctorEventConsumer) listenForDoctorCreated(ctx context.Context) error {
	c.logger.Println("Initializing consumer for doctor.created events...")

	msgs, err := c.messageConsumer.Consume(c.queueName)
	if err != nil {
		return c.logError("Failed to register consumer for doctor.created", err)
	}

	return c.processMessages(ctx, msgs, func(d amqp.Delivery) error {
		var event struct {
			ID       uuid.UUID `json:"id"`
			FullName string    `json:"name"`
		}
		if err := json.Unmarshal(d.Body, &event); err != nil {
			return c.logError("Failed to unmarshal doctor.created message", err)
		}

		c.logger.Printf("Processing doctor.created event for ID: %v, FullName: %v", event.ID, event.FullName)
		return c.handler.HandleDoctorCreated(event.ID, event.FullName)
	})
}

func (c *DoctorEventConsumer) listenForDoctorUpdated(ctx context.Context) error {
	c.logger.Println("Initializing consumer for doctor.updated events...")

	msgs, err := c.messageConsumer.Consume(c.queueName)
	if err != nil {
		return c.logError("Failed to register consumer for doctor.updated", err)
	}

	return c.processMessages(ctx, msgs, func(d amqp.Delivery) error {
		var event struct {
			ID            uuid.UUID              `json:"id"`
			UpdatedFields map[string]interface{} `json:"fields"`
		}
		if err := json.Unmarshal(d.Body, &event); err != nil {
			return c.logError("Failed to unmarshal doctor.updated message", err)
		}

		c.logger.Printf("Processing doctor.updated event for ID: %v, Fields: %v", event.ID, event.UpdatedFields)
		return c.handler.HandleDoctorUpdated(event.ID, event.UpdatedFields)
	})
}

func (c *DoctorEventConsumer) processMessages(
	ctx context.Context,
	msgs <-chan amqp.Delivery,
	handler func(d amqp.Delivery) error,
) error {
	for {
		select {
		case <-ctx.Done():
			c.logger.Println("Context done. Exiting message handler.")
			return nil
		case d, ok := <-msgs:
			if !ok {
				c.logger.Println("Message channel closed. Exiting message handler.")
				return nil
			}
			if err := handler(d); err != nil {
				c.logError("Failed to process message", err)
			}
		}
	}
}

func (c *DoctorEventConsumer) logError(message string, err error) error {
	c.logger.Printf("%s: %v", message, err)
	return err
}
