package doctors

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	contracts "medical-sas-api/services/contracts/wfs"

	"github.com/google/uuid"
	"github.com/streadway/amqp"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// Mock for DoctorWorkflowServiceContract
type MockDoctorWorkflowService struct {
	mock.Mock
}

func (m *MockDoctorWorkflowService) HandleDoctorCreated(doctorID uuid.UUID, fullName string) error {
	args := m.Called(doctorID, fullName)
	return args.Error(0)
}

func (m *MockDoctorWorkflowService) HandleDoctorUpdated(doctorID uuid.UUID, updatedFields map[string]interface{}) error {
	args := m.Called(doctorID, updatedFields)
	return args.Error(0)
}

// Mock for AMQP Channel
type MockChannel struct {
	mock.Mock
}

func (m *MockChannel) QueueDeclare(name string, durable, autoDelete, exclusive, noWait bool, args amqp.Table) (amqp.Queue, error) {
	return amqp.Queue{Name: name}, nil
}

func (m *MockChannel) Consume(queue, consumer string, autoAck, exclusive, noLocal, noWait bool, args amqp.Table) (<-chan amqp.Delivery, error) {
	msgs := make(chan amqp.Delivery, 1)
	m.Called(queue, consumer, autoAck, exclusive, noLocal, noWait, args)

	go func() {
		defer close(msgs)
	}()
	return msgs, nil
}

// NewDoctorEventSubscriber returns a new DoctorEventSubscriber instance
func NewDoctorEventSubscriber(channel contracts.ChannelInterface, workflowService contracts.DoctorWorkflowServiceContract, queueName string) *DoctorEventSubscriber {
	return &DoctorEventSubscriber{
		DoctorWorkflowService: workflowService,
		Channel:               channel,
		QueueName:             queueName,
		Timeout:               5 * time.Second, // Set a default timeout for tests
	}
}

// TestListenDoctorCreated verifies the DoctorCreated event handling
func TestListenDoctorCreated(t *testing.T) {
	mockWorkflowService := new(MockDoctorWorkflowService)
	mockChannel := new(MockChannel)

	queueName := "doctor.events"
	mockWorkflowService.On("HandleDoctorCreated", mock.Anything, mock.Anything).Return(nil)

	// Mock channel consumption
	msgs := make(chan amqp.Delivery, 1)
	mockChannel.On(
		"Consume",
		queueName,
		"",
		true,
		false,
		false,
		false,
		amqp.Table(nil),
	).Return(msgs, nil)

	// Create subscriber
	subscriber := NewDoctorEventSubscriber(mockChannel, mockWorkflowService, queueName)

	// Simulate a message
	msg := struct {
		ID       uuid.UUID `json:"id"`
		FullName string    `json:"name"`
	}{
		ID:       uuid.New(),
		FullName: "Dr. John Doe",
	}
	data, err := json.Marshal(msg)
	require.NoError(t, err)

	// Send the message to the mock channel
	msgs <- amqp.Delivery{Body: data}
	close(msgs)

	// Run the subscriber and check results
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	go func() {
		subscriber.ListenDoctorCreated()
	}()

	<-ctx.Done() // Wait until context expires or the test finishes

	if ctx.Err() == context.DeadlineExceeded {
		t.Errorf("Test failed: message was not consumed within 5 seconds")
	}

	mockWorkflowService.AssertCalled(t, "HandleDoctorCreated", msg.ID, msg.FullName)
}

// TestListenDoctorUpdated verifies the DoctorUpdated event handling
func TestListenDoctorUpdated(t *testing.T) {
	mockWorkflowService := new(MockDoctorWorkflowService)
	mockChannel := new(MockChannel)

	queueName := "doctor.events"
	mockWorkflowService.On("HandleDoctorUpdated", mock.Anything, mock.Anything).Return(nil)

	// Mock channel consumption
	msgs := make(chan amqp.Delivery, 1)
	mockChannel.On("Consume", queueName, "", true, false, false, false, nil).Return(msgs, nil)

	// Create subscriber
	subscriber := NewDoctorEventSubscriber(mockChannel, mockWorkflowService, queueName)

	// Simulate a message
	msg := struct {
		ID            uuid.UUID              `json:"id"`
		UpdatedFields map[string]interface{} `json:"fields"`
	}{
		ID: uuid.New(),
		UpdatedFields: map[string]interface{}{
			"specialization": "Cardiology",
		},
	}
	data, err := json.Marshal(msg)
	require.NoError(t, err)

	// Send the message to the mock channel
	msgs <- amqp.Delivery{Body: data}
	close(msgs)

	// Run the subscriber
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	go func() {
		subscriber.ListenDoctorUpdated()
	}()

	<-ctx.Done()

	// Validate the results
	if ctx.Err() == context.DeadlineExceeded {
		t.Errorf("Test failed: message was not consumed within 5 seconds")
	}
	mockWorkflowService.AssertCalled(t, "HandleDoctorUpdated", msg.ID, msg.UpdatedFields)
}
