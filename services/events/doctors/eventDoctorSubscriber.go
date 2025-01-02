package doctors

import (
	"encoding/json"
	"log"
	contracts "medical-sas-api/services/contracts/wfs"

	"github.com/google/uuid"
	"github.com/streadway/amqp"
)

type DoctorEventSubscriber struct {
	DoctorWorkflowService contracts.DoctorWorkflowServiceContract
	Channel               *amqp.Channel
	QueueName             string
}

func NewDoctorEventSubscriber(channel *amqp.Channel, doctorWorkflowService contracts.DoctorWorkflowServiceContract, queueName string) *DoctorEventSubscriber {
	_, err := channel.QueueDeclare(
		queueName,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatalf("Failed to declare queue: %v", err)
	}

	return &DoctorEventSubscriber{
		DoctorWorkflowService: doctorWorkflowService,
		Channel:               channel,
		QueueName:             queueName,
	}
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

	go s.handleMessages(msgs, func(d amqp.Delivery) error {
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

	log.Println("Listening for doctor.created events...")
	select {}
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

	go s.handleMessages(msgs, func(d amqp.Delivery) error {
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

	log.Println("Listening for doctor.updated events...")
	select {}
}
func (s *DoctorEventSubscriber) handleMessages(msgs <-chan amqp.Delivery, handler func(d amqp.Delivery) error) {
	for d := range msgs {
		if err := handler(d); err != nil {
			log.Printf("Failed to handle message: %v", err)
		}
	}
}
