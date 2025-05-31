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

var _ contracts.MedicalRecordServiceContract = (*MedicalRecordService)(nil)

type MedicalRecordService struct {
	DB *gorm.DB
}

func NewMedicalRecordService(db *gorm.DB) contracts.MedicalRecordServiceContract {
	return &UserService{DB: db}
}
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

	patientName := "" 
	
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
		ID:              uuid.New(), 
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
func (s *MedicalRecordService) LogAction(userID uuid.UUID, action, details string) error {
	
	query := `
        INSERT INTO logs (id, user_id, action, details, timestamp)
        VALUES ($1, $2, $3, $4, NOW())
    `
	logID := uuid.New()
	err := s.DB.Exec(query, logID, userID, action, details).Error
	return err
}

func (s *MedicalRecordService) GetByCreatedAt(createdAt time.Time) ([]domain.MedicalRecordResponseDTO, error) {
	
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
		
		err := rows.Scan(
			&record.ID, &record.PatientID, &record.PatientName, &record.DoctorID, &record.Diagnosis,
			&record.Treatment, &record.Notes, &record.CreatedAt, &record.UpdatedAt,
		)
		if err != nil { return nil, err}
		medicalRecords = append(medicalRecords, record)
	}
	return medicalRecords, nil
}

//var _ contracts.MedicalRecordServiceContract = &MedicalRecordService{} 

func (s *MedicalRecordService) Create(medicalRecord domain.MedicalRecordRequestDTO) (uuid.UUID, error) {
    newRecordID := uuid.New()
    
    recordEntity := &entities.MedicalRecord{
        ID:        newRecordID,
        PatientID: medicalRecord.PatientID,
        DoctorID:  medicalRecord.DoctorID,
        Diagnosis: medicalRecord.Diagnosis,
        Treatment: medicalRecord.Treatment,
        Notes:     medicalRecord.Notes,
        CreatedAt: time.Now(),
        UpdatedAt: time.Now(),
    }
    
    err := s.medicalRecordRepo.Create(recordEntity)
    if err != nil {
        logErr := s.LogAction(medicalRecord.PatientID, "CreateMedicalRecordFailed", err.Error())
        if logErr != nil {
            return uuid.Nil, fmt.Errorf("failed to log error: %w", logErr)
        }
        return uuid.Nil, fmt.Errorf("failed to create medical record: %w", err)
    }

    logErr := s.LogAction(medicalRecord.PatientID, "CreateMedicalRecordSuccess", "Record created successfully")
    if logErr != nil {
        return uuid.Nil, fmt.Errorf("record created but failed to log success: %w", logErr)
    }

    return newRecordID, nil
}