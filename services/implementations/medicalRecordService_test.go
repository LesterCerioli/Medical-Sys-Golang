package implementations_test

import (
	"errors"
	// Alias for DTOs, consistent with how the service implementation imports them
	domain "medical-sas-api/domain/dtos"
	"medical-sas-api/domain/entities"
	repoContracts "medical-sas-api/domain/repositories/contracts"
	serviceContracts "medical-sas-api/services/contracts" // Added import for service contracts
	"medical-sas-api/services/implementations"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm" // For gorm.ErrRecordNotFound
)

// MockMedicalRecordRepository
type MockMedicalRecordRepository struct {
	mock.Mock
}

var _ repoContracts.MedicalRecordRepositoryContract = (*MockMedicalRecordRepository)(nil) // Verify interface implementation

func (m *MockMedicalRecordRepository) Create(medicalRecord *entities.MedicalRecord) error {
	args := m.Called(medicalRecord)
	return args.Error(0)
}

func (m *MockMedicalRecordRepository) GetByCreatedAt(createdAt time.Time) ([]entities.MedicalRecord, error) {
	args := m.Called(createdAt)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]entities.MedicalRecord), args.Error(1)
}

func (m *MockMedicalRecordRepository) GetByID(id uuid.UUID) (*entities.MedicalRecord, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.MedicalRecord), args.Error(1)
}

func (m *MockMedicalRecordRepository) Update(medicalRecord *entities.MedicalRecord) error {
	args := m.Called(medicalRecord)
	return args.Error(0)
}

// MockHistoryMedicalRepository
type MockHistoryMedicalRepository struct {
	mock.Mock
}

var _ repoContracts.HistoryMedicalRepositoryContract = (*MockHistoryMedicalRepository)(nil) // Verify interface implementation

func (m *MockHistoryMedicalRepository) Create(historyRecord *entities.HistoryRecord) error {
	args := m.Called(historyRecord)
	return args.Error(0)
}

func (m *MockHistoryMedicalRepository) GetByMedicalRecordID(medicalRecordID string) ([]entities.HistoryRecord, error) {
	args := m.Called(medicalRecordID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]entities.HistoryRecord), args.Error(1)
}

func (m *MockHistoryMedicalRepository) GetByTimestamp(start time.Time, end time.Time) ([]entities.HistoryRecord, error) {
	args := m.Called(start, end)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]entities.HistoryRecord), args.Error(1)
}

func (m *MockHistoryMedicalRepository) DeleteByMedicalRecordID(medicalRecordID string) error {
	args := m.Called(medicalRecordID)
	return args.Error(0)
}

// MockPatientRepository
type MockPatientRepository struct {
	mock.Mock
}

var _ repoContracts.PatientRepository = (*MockPatientRepository)(nil) // Verify interface implementation


func (m *MockPatientRepository) Create(patient *entities.Patient) error {
	args := m.Called(patient)
	return args.Error(0)
}

func (m *MockPatientRepository) Update(patient *entities.Patient) error {
	args := m.Called(patient)
	return args.Error(0)
}

func (m *MockPatientRepository) Delete(patientID uuid.UUID) error {
	args := m.Called(patientID)
	return args.Error(0)
}

func (m *MockPatientRepository) GetByCPF(cpf string) (*entities.Patient, error) {
	args := m.Called(cpf)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Patient), args.Error(1)
}
func (m *MockPatientRepository) GetBySSN(ssn string) (*entities.Patient, error) {
	args := m.Called(ssn)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Patient), args.Error(1)
}


func (m *MockPatientRepository) GetByName(name string) ([]entities.Patient, error) {
	args := m.Called(name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]entities.Patient), args.Error(1)
}


func (m *MockPatientRepository) GetByDOB(dob time.Time) ([]entities.Patient, error) {
	args := m.Called(dob)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]entities.Patient), args.Error(1)
}

func (m *MockPatientRepository) GetAll(organizationID uuid.UUID) ([]entities.Patient, error) {
	args := m.Called(organizationID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]entities.Patient), args.Error(1)
}

func (m *MockPatientRepository) GetByDateRange(organizationID uuid.UUID, startDate, endDate time.Time) ([]entities.Patient, error) {
	args := m.Called(organizationID, startDate, endDate)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]entities.Patient), args.Error(1)
}

// Helper to setup service with mocks
func setupServiceWithMocks() (serviceContracts.MedicalRecordServiceContract, *MockMedicalRecordRepository, *MockHistoryMedicalRepository, *MockPatientRepository) {
	mockMedicalRepo := new(MockMedicalRecordRepository)
	mockHistoryRepo := new(MockHistoryMedicalRepository)
	mockPatientRepo := new(MockPatientRepository)

	// service is of type serviceContracts.MedicalRecordServiceContract because NewMedicalRecordService returns the interface
	service := implementations.NewMedicalRecordService(nil, mockMedicalRepo, mockHistoryRepo, mockPatientRepo)
	// The return statement correctly returns 'service' which matches the function signature's first return type.
	return service, mockMedicalRepo, mockHistoryRepo, mockPatientRepo
}

// TestGetMedicalRecordByID_Success
func TestGetMedicalRecordByID_Success(t *testing.T) {
	service, mockMedicalRepo, mockHistoryRepo, _ := setupServiceWithMocks()

	recordID := uuid.New()
	patientID := uuid.New()
	doctorID := uuid.New()
	now := time.Now()

	mockRecord := &entities.MedicalRecord{
		ID:        recordID,
		PatientID: patientID,
		DoctorID:  doctorID,
		Diagnosis: "Flu",
		Treatment: "Rest",
		Notes:     "Standard case",
		CreatedAt: now,
		UpdatedAt: now,
	}
	mockHistory := []entities.HistoryRecord{
		{ID: uuid.New(), MedicalRecordID: recordID, Action: "Initial Checkup", Details: "Patient presented symptoms.", Timestamp: now},
	}

	mockMedicalRepo.On("GetByID", recordID).Return(mockRecord, nil)
	mockHistoryRepo.On("GetByMedicalRecordID", recordID.String()).Return(mockHistory, nil)

	dto, err := service.GetMedicalRecordByID(recordID)

	assert.NoError(t, err)
	assert.NotNil(t, dto)
	assert.Equal(t, recordID, dto.ID)
	assert.Equal(t, patientID, dto.PatientID)
	assert.Equal(t, doctorID, dto.DoctorID)
	assert.Equal(t, "Flu", dto.Diagnosis)
	assert.Equal(t, "", dto.PatientName)
	assert.Len(t, dto.History, 1)
	if len(dto.History) > 0 {
		assert.Equal(t, mockHistory[0].Action, dto.History[0].Action)
	}

	mockMedicalRepo.AssertExpectations(t)
	mockHistoryRepo.AssertExpectations(t)
}

// TestGetMedicalRecordByID_NotFound
func TestGetMedicalRecordByID_NotFound(t *testing.T) {
	service, mockMedicalRepo, _, _ := setupServiceWithMocks()
	recordID := uuid.New()

	mockMedicalRepo.On("GetByID", recordID).Return(nil, gorm.ErrRecordNotFound)

	dto, err := service.GetMedicalRecordByID(recordID)

	assert.Error(t, err)
	assert.Nil(t, dto)
	assert.Contains(t, err.Error(), "medical record not found")

	mockMedicalRepo.AssertExpectations(t)
}

// TestGetMedicalRecordByID_HistoryFetchError
func TestGetMedicalRecordByID_HistoryFetchError(t *testing.T) {
	service, mockMedicalRepo, mockHistoryRepo, _ := setupServiceWithMocks()

	recordID := uuid.New()
	patientID := uuid.New()
	now := time.Now()
	mockRecord := &entities.MedicalRecord{ID: recordID, PatientID: patientID, CreatedAt: now, UpdatedAt: now}

	mockMedicalRepo.On("GetByID", recordID).Return(mockRecord, nil)
	mockHistoryRepo.On("GetByMedicalRecordID", recordID.String()).Return([]entities.HistoryRecord{}, errors.New("failed to fetch history"))

	dto, err := service.GetMedicalRecordByID(recordID)

	assert.NoError(t, err)
	assert.NotNil(t, dto)
	assert.Equal(t, recordID, dto.ID)
	assert.Empty(t, dto.History)

	mockMedicalRepo.AssertExpectations(t)
	mockHistoryRepo.AssertExpectations(t)
}

// TestAddConsultationToMedicalRecord_Success
func TestAddConsultationToMedicalRecord_Success(t *testing.T) {
	service, mockMedicalRepo, mockHistoryRepo, _ := setupServiceWithMocks()

	recordID := uuid.New()
	requestDTO := domain.AddHistoryRecordRequestDTO{ // Use aliased domain for DTO
		Action:  "Follow-up",
		Details: "Patient recovering well.",
	}
	// Ensure UpdatedAt is distinct enough to check modification
	mockedMedicalRecord := &entities.MedicalRecord{ID: recordID, PatientID: uuid.New(), UpdatedAt: time.Now().Add(-time.Hour)}
	originalUpdatedAt := mockedMedicalRecord.UpdatedAt // Store original UpdatedAt

	mockMedicalRepo.On("GetByID", recordID).Return(mockedMedicalRecord, nil).Once()
	mockHistoryRepo.On("Create", mock.AnythingOfType("*entities.HistoryRecord")).Return(nil).Run(func(args mock.Arguments) {
		arg := args.Get(0).(*entities.HistoryRecord)
		assert.Equal(t, recordID, arg.MedicalRecordID)
		assert.Equal(t, requestDTO.Action, arg.Action)
		assert.Equal(t, requestDTO.Details, arg.Details)
	}).Once()
	// Store current time before update to check if UpdatedAt is modified correctly
	// timeBeforeUpdate := time.Now()
	mockMedicalRepo.On("Update", mock.AnythingOfType("*entities.MedicalRecord")).Return(nil).Run(func(args mock.Arguments) {
		arg := args.Get(0).(*entities.MedicalRecord)
		// Check if UpdatedAt was modified to be after its original value
		assert.True(t, arg.UpdatedAt.After(originalUpdatedAt))
		// assert.WithinDuration(t, timeBeforeUpdate, arg.UpdatedAt, time.Second*2) // Check if UpdatedAt is recent
	}).Once()

	dto, err := service.AddConsultationToMedicalRecord(recordID, requestDTO)

	assert.NoError(t, err)
	assert.NotNil(t, dto)
	assert.Equal(t, recordID, dto.MedicalRecordID)
	assert.Equal(t, requestDTO.Action, dto.Action)
	assert.Equal(t, requestDTO.Details, dto.Details)
	assert.NotNil(t, dto.ID)
	assert.WithinDuration(t, time.Now(), dto.Timestamp, time.Second*5)

	mockMedicalRepo.AssertExpectations(t)
	mockHistoryRepo.AssertExpectations(t)
}

// TestAddConsultationToMedicalRecord_MedicalRecordNotFound
func TestAddConsultationToMedicalRecord_MedicalRecordNotFound(t *testing.T) {
	service, mockMedicalRepo, _, _ := setupServiceWithMocks()
	recordID := uuid.New()
	requestDTO := domain.AddHistoryRecordRequestDTO{Action: "Test", Details: "Test"}

	mockMedicalRepo.On("GetByID", recordID).Return(nil, gorm.ErrRecordNotFound)

	dto, err := service.AddConsultationToMedicalRecord(recordID, requestDTO)

	assert.Error(t, err)
	assert.Nil(t, dto)
	assert.Contains(t, err.Error(), "not found")

	mockMedicalRepo.AssertExpectations(t)
}

// TestAddConsultationToMedicalRecord_HistoryCreationFails
func TestAddConsultationToMedicalRecord_HistoryCreationFails(t *testing.T) {
	service, mockMedicalRepo, mockHistoryRepo, _ := setupServiceWithMocks()
	recordID := uuid.New()
	requestDTO := domain.AddHistoryRecordRequestDTO{Action: "Test", Details: "Test"}
	mockedMedicalRecord := &entities.MedicalRecord{ID: recordID, PatientID: uuid.New()}

	mockMedicalRepo.On("GetByID", recordID).Return(mockedMedicalRecord, nil)
	mockHistoryRepo.On("Create", mock.AnythingOfType("*entities.HistoryRecord")).Return(errors.New("DB error on create"))

	dto, err := service.AddConsultationToMedicalRecord(recordID, requestDTO)

	assert.Error(t, err)
	assert.Nil(t, dto)
	assert.Contains(t, err.Error(), "failed to create history record")

	mockMedicalRepo.AssertExpectations(t)
	mockHistoryRepo.AssertExpectations(t)
}

// TestAddConsultationToMedicalRecord_MedicalRecordUpdateFails
func TestAddConsultationToMedicalRecord_MedicalRecordUpdateFails(t *testing.T) {
	service, mockMedicalRepo, mockHistoryRepo, _ := setupServiceWithMocks()
	recordID := uuid.New()
	requestDTO := domain.AddHistoryRecordRequestDTO{Action: "Test", Details: "Test"}
	mockedMedicalRecord := &entities.MedicalRecord{ID: recordID, PatientID: uuid.New()}

	mockMedicalRepo.On("GetByID", recordID).Return(mockedMedicalRecord, nil)
	mockHistoryRepo.On("Create", mock.AnythingOfType("*entities.HistoryRecord")).Return(nil)
	mockMedicalRepo.On("Update", mock.AnythingOfType("*entities.MedicalRecord")).Return(errors.New("DB error on update"))

	dto, err := service.AddConsultationToMedicalRecord(recordID, requestDTO)

	assert.Error(t, err)
	assert.Nil(t, dto)
	assert.Contains(t, err.Error(), "failed to update medical record timestamp")

	mockMedicalRepo.AssertExpectations(t)
	mockHistoryRepo.AssertExpectations(t)
}

// Ensure all mock structs correctly implement their respective interfaces
// These lines are mostly for compile-time checks within an IDE or during compilation
var (
	_ repoContracts.MedicalRecordRepositoryContract = (*MockMedicalRecordRepository)(nil)
	_ repoContracts.HistoryMedicalRepositoryContract = (*MockHistoryMedicalRepository)(nil)
	_ repoContracts.PatientRepository = (*MockPatientRepository)(nil)
)
