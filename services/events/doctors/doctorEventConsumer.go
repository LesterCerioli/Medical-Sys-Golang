package doctors

import (
	"encoding/json"
	"log"
	contracts "medical-sas-api/services/contracts/wfs"

	"github.com/google/uuid"
	"github.com/streadway/amqp"
)

type DoctorEventConsumer struct {
	DoctorWorkflowService contracts.DoctorWorkflowServiceContract
	Channel               contracts.ChannelInterface
	QueueName             string
}

// NewDoctorEventConsumer creates a new instance of DoctorEventConsumer
// func NewDoctorEventConsumer(channel contracts.ChannelInterface.ChannelInterface, doctorWorkflowService wfs.DoctorWorkflowServiceContract, queueName string) *DoctorEventConsumer {
// return &DoctorEventConsumer{
// DoctorWorkflowService: doctorWorkflowService,
// Channel:               channel,
// QueueName:             queueName,
// }
// }
func (c *DoctorEventConsumer) ListenForDoctorCreated() {
	msgs, err := c.Channel.Consume(
		c.QueueName,
		"",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatalf("Failed to register consumer for doctor.created: %v", err)
	}

	go c.handleMessages(msgs, func(d amqp.Delivery) error {
		var event struct {
			ID       uuid.UUID `json:"id"`
			FullName string    `json:"name"`
		}
		if err := json.Unmarshal(d.Body, &event); err != nil {
			log.Printf("Failed to unmarshal doctor.created message: %v", err)
			return err
		}
		log.Printf("Processing doctor.created event: %+v", event)
		return c.DoctorWorkflowService.HandleDoctorCreated(event.ID, event.FullName)
	})

	log.Println("Listening for doctor.created events...")
	select {}
}
func (c *DoctorEventConsumer) ListenForDoctorUpdated() {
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

	go c.handleMessages(msgs, func(d amqp.Delivery) error {
		var event struct {
			ID            uuid.UUID              `json:"id"`
			UpdatedFields map[string]interface{} `json:"fields"`
		}
		if err := json.Unmarshal(d.Body, &event); err != nil {
			log.Printf("Failed to unmarshal doctor.updated message: %v", err)
			return err
		}
		log.Printf("Processing doctor.updated event: %+v", event)
		return c.DoctorWorkflowService.HandleDoctorUpdated(event.ID, event.UpdatedFields)
	})

	log.Println("Listening for doctor.updated events...")
	select {}
}
func (c *DoctorEventConsumer) handleMessages(msgs <-chan amqp.Delivery, handler func(d amqp.Delivery) error) {
	for d := range msgs {
		if err := handler(d); err != nil {
			log.Printf("Failed to process message: %v", err)
		}
	}
}
