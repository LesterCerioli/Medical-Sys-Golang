package doctors

import (
	"encoding/json"
	"testing"

	contracts "medical-sas-api/services/contracts/wfs"

	"github.com/google/uuid"
	"github.com/streadway/amqp"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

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

type MockChannel struct {
	mock.Mock
}

func (m *MockChannel) QueueDeclare(name string, durable, autoDelete, exclusive, noWait bool, args amqp.Table) (amqp.Queue, error) {
	return amqp.Queue{Name: name}, nil
}

func (m *MockChannel) Consume(queue, consumer string, autoAck, exclusive, noLocal, noWait bool, args amqp.Table) (<-chan amqp.Delivery, error) {
	msgs := make(chan amqp.Delivery)
	go func() {
		defer close(msgs)
	}()
	return msgs, nil
}
func NewDoctorEventSubscriber(channel contracts.ChannelInterface, workflowService contracts.DoctorWorkflowServiceContract, queueName string) *DoctorEventSubscriber {
	return &DoctorEventSubscriber{
		DoctorWorkflowService: workflowService,
		Channel:               channel,
		QueueName:             queueName,
	}
}
func TestListenDoctorCreated(t *testing.T) {
	mockWorkflowService := new(MockDoctorWorkflowService)
	mockChannel := new(MockChannel)

	queueName := "doctor.events"
	mockWorkflowService.On("HandleDoctorCreated", mock.Anything, mock.Anything).Return(nil)

	subscriber := NewDoctorEventSubscriber(mockChannel, mockWorkflowService, queueName)

	msg := struct {
		ID       uuid.UUID `json:"id"`
		FullName string    `json:"name"`
	}{
		ID:       uuid.New(),
		FullName: "Dr. John Doe",
	}
	data, err := json.Marshal(msg)
	require.NoError(t, err)

	msgs := make(chan amqp.Delivery, 1)
	msgs <- amqp.Delivery{Body: data}
	close(msgs)

	mockChannel.On("Consume", queueName, mock.Anything, true, false, false, false, nil).Return(msgs, nil)

	go subscriber.ListenDoctorCreated()

	mockWorkflowService.AssertCalled(t, "HandleDoctorCreated", msg.ID, msg.FullName)
}

func TestListenDoctorUpdated(t *testing.T) {
	mockWorkflowService := new(MockDoctorWorkflowService)
	mockChannel := new(MockChannel)

	queueName := "doctor.events"
	mockWorkflowService.On("HandleDoctorUpdated", mock.Anything, mock.Anything).Return(nil)

	subscriber := NewDoctorEventSubscriber(mockChannel, mockWorkflowService, queueName)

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

	msgs := make(chan amqp.Delivery, 1)
	msgs <- amqp.Delivery{Body: data}
	close(msgs)

	mockChannel.On("Consume", queueName, mock.Anything, true, false, false, false, nil).Return(msgs, nil)

	go subscriber.ListenDoctorUpdated()

	mockWorkflowService.AssertCalled(t, "HandleDoctorUpdated", msg.ID, msg.UpdatedFields)
}
