package implementations

import (
	domain "medical-sas-api/domain/dtos"
	"medical-sas-api/services/contracts"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type MedicalRecordService struct {
	DB *gorm.DB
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

// GetByCreatedAt implements contracts.MedicalRecordServiceContract.
func (s *MedicalRecordService) GetByCreatedAt(createdAt time.Time) ([]domain.MedicalRecordResponseDTO, error) {
	// SQL query to fetch medical records by created_at date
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

	// Slice to hold the results
	var records []domain.MedicalRecordResponseDTO

	// Execute the query
	rows, err := s.DB.Raw(query, createdAt.Format("2006-01-02")).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Iterate through the rows and map them to MedicalRecordResponseDTO
	for rows.Next() {
		var record domain.MedicalRecordResponseDTO
		err := rows.Scan(
			&record.ID,
			&record.PatientID,
			&record.DoctorID,
			&record.Diagnosis,
			&record.Treatment,
			&record.Notes,
			&record.CreatedAt,
			&record.UpdatedAt,
			&record.PatientName,
		)
		if err != nil {
			return nil, err
		}
		records = append(records, record)
	}

	return records, nil
}

// GetByPatientName implements contracts.MedicalRecordServiceContract.
func (s *MedicalRecordService) GetByPatientName(patientName string) ([]domain.MedicalRecordResponseDTO, error) {
	// Query to fetch medical records by patient name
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

	// Slice to hold the results
	var records []domain.MedicalRecordResponseDTO

	// Execute the query
	rows, err := s.DB.Raw(query, patientName).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Iterate through the rows and map them to MedicalRecordResponseDTO
	for rows.Next() {
		var record domain.MedicalRecordResponseDTO
		err := rows.Scan(
			&record.ID,
			&record.PatientID,
			&record.DoctorID,
			&record.Diagnosis,
			&record.Treatment,
			&record.Notes,
			&record.CreatedAt,
			&record.UpdatedAt,
			&record.PatientName,
		)
		if err != nil {
			return nil, err
		}
		records = append(records, record)
	}

	return records, nil
}

// GetByUpdatedAt implements contracts.MedicalRecordServiceContract.
func (s *MedicalRecordService) GetByUpdatedAt(updatedAt time.Time) ([]domain.MedicalRecordResponseDTO, error) {
	// Define a slice to store the results
	var medicalRecords []domain.MedicalRecordResponseDTO

	// SQL query
	query := `
		SELECT 
			mr.id, 
			mr.patient_id, 
			p.name AS patient_name, 
			mr.doctor_id, 
			mr.diagnosis, 
			mr.treatment, 
			mr.notes, 
			mr.created_at, 
			mr.updated_at
		FROM 
			medical_records mr
		JOIN 
			patients p ON mr.patient_id = p.id
		WHERE 
			mr.updated_at = $1
	`

	// Execute the query
	rows, err := s.DB.Raw(query, updatedAt).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Iterate through the rows
	for rows.Next() {
		var record domain.MedicalRecordResponseDTO
		err := rows.Scan(
			&record.ID,
			&record.PatientID,
			&record.PatientName,
			&record.DoctorID,
			&record.Diagnosis,
			&record.Treatment,
			&record.Notes,
			&record.CreatedAt,
			&record.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		medicalRecords = append(medicalRecords, record)
	}

	return medicalRecords, nil
}

// GetMedicalRecordList implements contracts.MedicalRecordServiceContract.
func (s *MedicalRecordService) GetMedicalRecordList() ([]domain.MedicalRecordResponseDTO, error) {
	// Define a slice to store the results
	var medicalRecords []domain.MedicalRecordResponseDTO

	// SQL query
	query := `
		SELECT 
			mr.id, 
			mr.patient_id, 
			p.name AS patient_name, 
			mr.doctor_id, 
			mr.diagnosis, 
			mr.treatment, 
			mr.notes, 
			mr.created_at, 
			mr.updated_at
		FROM 
			medical_records mr
		JOIN 
			patients p ON mr.patient_id = p.id
	`

	// Execute the query
	rows, err := s.DB.Raw(query).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Iterate through the rows
	for rows.Next() {
		var record domain.MedicalRecordResponseDTO
		err := rows.Scan(
			&record.ID,
			&record.PatientID,
			&record.PatientName,
			&record.DoctorID,
			&record.Diagnosis,
			&record.Treatment,
			&record.Notes,
			&record.CreatedAt,
			&record.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		medicalRecords = append(medicalRecords, record)
	}

	return medicalRecords, nil
}

// Ensure MedicalRecordService implements the MedicalRecordServiceContract interface
var _ contracts.MedicalRecordServiceContract = &MedicalRecordService{}

func (s *MedicalRecordService) Create(medicalRecord domain.MedicalRecordRequestDTO) (uuid.UUID, error) {
	newRecordID := uuid.New()

	query := `
       INSERT INTO medical_records
       (id, patient_id, doctor_id, diagnosis, treatment, notes, created_at, updated_at)
       VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW())
   `

	err := s.DB.Exec(
		query,
		newRecordID,
		medicalRecord.PatientID,
		medicalRecord.DoctorID,
		medicalRecord.Diagnosis,
		medicalRecord.Treatment,
		medicalRecord.Notes,
	).Error
	// Log the result
	userID := medicalRecord.PatientID // Use the patient ID as a placeholder for the user

	if err != nil {
		logErr := s.LogAction(userID, "CreateMedicalRecordFailed", err.Error())
		if logErr != nil {
			return uuid.Nil, logErr
		}
		return uuid.Nil, err
	}
	logErr := s.LogAction(userID, "CreateMedicalRecordSuccess", "Record created successfully.")
	if logErr != nil {
		return uuid.Nil, logErr
	}

	return newRecordID, nil
}
