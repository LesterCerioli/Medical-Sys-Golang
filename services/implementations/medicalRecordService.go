package implementations

import (
	"fmt"
	"medical-sas-api/domain/entities"
	repoContracts "medical-sas-api/domain/repositories/contracts"
	"medical-sas-api/services/contracts"
	"time"

	domain "medical-sas-api/domain/dtos" // DTOs are in package domain, imported from medical-sas-api/domain/dtos

	"github.com/google/uuid"
	"gorm.io/gorm" // Keep for existing methods until fully refactored
)

type MedicalRecordService struct {
	DB                 *gorm.DB // Keep for existing methods until fully refactored
	medicalRecordRepo  repoContracts.MedicalRecordRepositoryContract
	historyMedicalRepo repoContracts.HistoryMedicalRepositoryContract
	patientRepo        repoContracts.PatientRepository // PatientRepositoryContract is named PatientRepository
}

// NewMedicalRecordService creates a new MedicalRecordService
func NewMedicalRecordService(
	db *gorm.DB, // Keep for now
	medicalRecordRepo repoContracts.MedicalRecordRepositoryContract,
	historyMedicalRepo repoContracts.HistoryMedicalRepositoryContract,
	patientRepo repoContracts.PatientRepository,
) contracts.MedicalRecordServiceContract {
	return &MedicalRecordService{
		DB:                 db, // Keep for now
		medicalRecordRepo:  medicalRecordRepo,
		historyMedicalRepo: historyMedicalRepo,
		patientRepo:        patientRepo,
	}
}

// GetMedicalRecordByID retrieves a medical record by its ID.
func (s *MedicalRecordService) GetMedicalRecordByID(id uuid.UUID) (*domain.MedicalRecordResponseDTO, error) {
	medicalRecordEntity, err := s.medicalRecordRepo.GetByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("medical record not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get medical record by ID: %w", err)
	}

	historyEntities, err := s.historyMedicalRepo.GetByMedicalRecordID(id.String())
	if err != nil {
		// Non-critical error, we can return the medical record without history
		// Or decide to return an error: return nil, fmt.Errorf("failed to get history for medical record: %w", err)
		// For now, logging it and proceeding.
		fmt.Printf("Warning: failed to get history for medical record %s: %v\n", id.String(), err)
	}

	historyDTOs := make([]domain.HistoryRecordDTO, 0, len(historyEntities))
	for _, hEntity := range historyEntities {
		historyDTOs = append(historyDTOs, domain.HistoryRecordDTO{
			ID:              hEntity.ID,
			MedicalRecordID: hEntity.MedicalRecordID,
			Action:          hEntity.Action,
			Details:         hEntity.Details,
			Timestamp:       hEntity.Timestamp,
		})
	}

	patientName := "" // Default to blank
	// TODO: Implement fetching of patient name.
	// The current patientRepository does not have GetByID.
	// We might need to call patientRepo.GetByCPF or similar if we can get CPF from somewhere,
	// or update patientRepo to have GetByID.
	// For now, PatientName will be empty.
	// if medicalRecordEntity.PatientID != uuid.Nil && s.patientRepo != nil {
	// 	patientEntity, err := s.patientRepo.GetByID(medicalRecordEntity.PatientID) // Assuming GetByID exists
	// 	if err != nil {
	// 		fmt.Printf("Warning: failed to get patient details for PatientID %s: %v\n", medicalRecordEntity.PatientID, err)
	// 	} else if patientEntity != nil {
	// 		patientName = patientEntity.Name
	// 	}
	// }


	responseDTO := &domain.MedicalRecordResponseDTO{
		ID:          medicalRecordEntity.ID,
		PatientID:   medicalRecordEntity.PatientID,
		PatientName: patientName,
		DoctorID:    medicalRecordEntity.DoctorID,
		Diagnosis:   medicalRecordEntity.Diagnosis,
		Treatment:   medicalRecordEntity.Treatment,
		Notes:       medicalRecordEntity.Notes,
		CreatedAt:   medicalRecordEntity.CreatedAt,
		UpdatedAt:   medicalRecordEntity.UpdatedAt,
		History:     historyDTOs,
	}

	return responseDTO, nil
}

// AddConsultationToMedicalRecord adds a new consultation (history record) to an existing medical record.
func (s *MedicalRecordService) AddConsultationToMedicalRecord(recordID uuid.UUID, request domain.AddHistoryRecordRequestDTO) (*domain.HistoryRecordDTO, error) {
	medicalRecord, err := s.medicalRecordRepo.GetByID(recordID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("medical record not found with ID %s: %w", recordID, err)
		}
		return nil, fmt.Errorf("failed to get medical record by ID %s: %w", recordID, err)
	}

	historyEntity := &entities.HistoryRecord{
		ID:              uuid.New(), // Generate new UUID for the history record
		MedicalRecordID: recordID,
		Action:          request.Action,
		Details:         request.Details,
		Timestamp:       time.Now(),
	}

	if err := s.historyMedicalRepo.Create(historyEntity); err != nil {
		return nil, fmt.Errorf("failed to create history record: %w", err)
	}

	medicalRecord.UpdatedAt = time.Now()
	if err := s.medicalRecordRepo.Update(medicalRecord); err != nil {
		// Attempt to roll back history creation? Or log inconsistency.
		// For now, just return error.
		return nil, fmt.Errorf("failed to update medical record timestamp: %w", err)
	}

	responseDTO := &domain.HistoryRecordDTO{
		ID:              historyEntity.ID,
		MedicalRecordID: historyEntity.MedicalRecordID,
		Action:          historyEntity.Action,
		Details:         historyEntity.Details,
		Timestamp:       historyEntity.Timestamp,
	}

	return responseDTO, nil
}

// --- Existing methods (need refactoring to use repositories instead of s.DB) ---

func (s *MedicalRecordService) LogAction(userID uuid.UUID, action, details string) error {
	// This method still uses s.DB directly. Needs refactor if a LogRepository is introduced.
	// For now, keeping it as is if it's used by other methods not being refactored.
	// If it's only used by methods being refactored, this could be removed or adapted.
	query := `
        INSERT INTO logs (id, user_id, action, details, timestamp)
        VALUES ($1, $2, $3, $4, NOW())
    `
	logID := uuid.New()
	err := s.DB.Exec(query, logID, userID, action, details).Error
	return err
}

func (s *MedicalRecordService) GetByCreatedAt(createdAt time.Time) ([]domain.MedicalRecordResponseDTO, error) {
	// TODO: Refactor to use s.medicalRecordRepo and s.patientRepo
	// This is a placeholder implementation and will likely break or be inefficient.
	fmt.Println("GetByCreatedAt needs refactoring to use repositories")
	query := `
		SELECT 
			mr.id, mr.patient_id, mr.doctor_id, mr.diagnosis, mr.treatment, mr.notes, 
			mr.created_at, mr.updated_at, p.name AS patient_name
		FROM 
			medical_records mr
		JOIN 
			patients p ON mr.patient_id = p.id
		WHERE 
			DATE(mr.created_at) = $1
	`
	var records []domain.MedicalRecordResponseDTO
	rows, err := s.DB.Raw(query, createdAt.Format("2006-01-02")).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var record domain.MedicalRecordResponseDTO
		// Scan logic...
		err := rows.Scan(
			&record.ID, &record.PatientID, &record.DoctorID, &record.Diagnosis,
			&record.Treatment, &record.Notes, &record.CreatedAt, &record.UpdatedAt, &record.PatientName,
		)
		if err != nil { return nil, err}
		records = append(records, record)
	}
	return records, nil
}

func (s *MedicalRecordService) GetByPatientName(patientName string) ([]domain.MedicalRecordResponseDTO, error) {
	// TODO: Refactor to use s.medicalRecordRepo and s.patientRepo
	fmt.Println("GetByPatientName needs refactoring to use repositories")
	query := `
		SELECT 
			mr.id, mr.patient_id, mr.doctor_id, mr.diagnosis, mr.treatment, mr.notes, 
			mr.created_at, mr.updated_at, p.name AS patient_name
		FROM 
			medical_records mr
		JOIN 
			patients p ON mr.patient_id = p.id
		WHERE 
			LOWER(p.name) = LOWER($1)
	`
	var records []domain.MedicalRecordResponseDTO
	rows, err := s.DB.Raw(query, patientName).Rows()
	if err != nil { return nil, err }
	defer rows.Close()
	for rows.Next() {
		var record domain.MedicalRecordResponseDTO
		// Scan logic...
		err := rows.Scan(
			&record.ID, &record.PatientID, &record.DoctorID, &record.Diagnosis,
			&record.Treatment, &record.Notes, &record.CreatedAt, &record.UpdatedAt, &record.PatientName,
		)
		if err != nil { return nil, err}
		records = append(records, record)
	}
	return records, nil
}

func (s *MedicalRecordService) GetByUpdatedAt(updatedAt time.Time) ([]domain.MedicalRecordResponseDTO, error) {
	// TODO: Refactor to use s.medicalRecordRepo and s.patientRepo
	fmt.Println("GetByUpdatedAt needs refactoring to use repositories")
	var medicalRecords []domain.MedicalRecordResponseDTO
	query := `
		SELECT 
			mr.id, mr.patient_id, p.name AS patient_name, mr.doctor_id, mr.diagnosis,
			mr.treatment, mr.notes, mr.created_at, mr.updated_at
		FROM 
			medical_records mr
		JOIN 
			patients p ON mr.patient_id = p.id
		WHERE 
			mr.updated_at = $1
	`
	rows, err := s.DB.Raw(query, updatedAt).Rows()
	if err != nil { return nil, err }
	defer rows.Close()
	for rows.Next() {
		var record domain.MedicalRecordResponseDTO
		// Scan logic...
		err := rows.Scan(
			&record.ID, &record.PatientID, &record.PatientName, &record.DoctorID, &record.Diagnosis,
			&record.Treatment, &record.Notes, &record.CreatedAt, &record.UpdatedAt,
		)
		if err != nil { return nil, err}
		medicalRecords = append(medicalRecords, record)
	}
	return medicalRecords, nil
}

func (s *MedicalRecordService) GetMedicalRecordList() ([]domain.MedicalRecordResponseDTO, error) {
	// TODO: Refactor to use s.medicalRecordRepo and s.patientRepo
	fmt.Println("GetMedicalRecordList needs refactoring to use repositories")
	var medicalRecords []domain.MedicalRecordResponseDTO
	query := `
		SELECT 
			mr.id, mr.patient_id, p.name AS patient_name, mr.doctor_id, mr.diagnosis,
			mr.treatment, mr.notes, mr.created_at, mr.updated_at
		FROM 
			medical_records mr
		JOIN 
			patients p ON mr.patient_id = p.id
	`
	rows, err := s.DB.Raw(query).Rows()
	if err != nil { return nil, err }
	defer rows.Close()
	for rows.Next() {
		var record domain.MedicalRecordResponseDTO
		// Scan logic...
		err := rows.Scan(
			&record.ID, &record.PatientID, &record.PatientName, &record.DoctorID, &record.Diagnosis,
			&record.Treatment, &record.Notes, &record.CreatedAt, &record.UpdatedAt,
		)
		if err != nil { return nil, err}
		medicalRecords = append(medicalRecords, record)
	}
	return medicalRecords, nil
}

var _ contracts.MedicalRecordServiceContract = &MedicalRecordService{} // Verify interface implementation

func (s *MedicalRecordService) Create(medicalRecord domain.MedicalRecordRequestDTO) (uuid.UUID, error) {
	// TODO: Refactor to use s.medicalRecordRepo
	// This method will be broken until refactored.
	fmt.Println("Create needs refactoring to use repositories")
	newRecordID := uuid.New()
	// The following recordEntity is unused as this function currently uses direct DB exec.
	// It's part of a pending refactor to use s.medicalRecordRepo.Create(recordEntity).
	// For now, it's removed to fix the build.
	// recordEntity := &entities.MedicalRecord{
	// 	ID:        newRecordID,
	// 	PatientID: medicalRecord.PatientID,
	// 	DoctorID:  medicalRecord.DoctorID,
	// 	Diagnosis: medicalRecord.Diagnosis,
	// 	Treatment: medicalRecord.Treatment,
	// 	Notes:     medicalRecord.Notes,
	// }
	// err := s.medicalRecordRepo.Create(recordEntity) // This is the target
	// For now, using old DB logic to avoid breaking too much, though this is not ideal
	query := `
       INSERT INTO medical_records
       (id, patient_id, doctor_id, diagnosis, treatment, notes, created_at, updated_at)
       VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW())
   `
	err := s.DB.Exec(query, newRecordID, medicalRecord.PatientID, medicalRecord.DoctorID,
		medicalRecord.Diagnosis, medicalRecord.Treatment, medicalRecord.Notes).Error

	userID := medicalRecord.PatientID
	if err != nil {
		logErr := s.LogAction(userID, "CreateMedicalRecordFailed", err.Error())
		if logErr != nil { return uuid.Nil, logErr }
		return uuid.Nil, err
	}
	logErr := s.LogAction(userID, "CreateMedicalRecordSuccess", "Record created successfully.")
	if logErr != nil { return uuid.Nil, logErr }
	return newRecordID, nil
}
