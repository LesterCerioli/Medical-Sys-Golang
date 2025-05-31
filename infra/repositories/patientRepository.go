package repositories

import (
	"medical-sas-api/domain/entities"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type GormPatientRepository struct {
	db *gorm.DB
}

// NewPatientRepository creates a new patient repository instance
func NewPatientRepository(db *gorm.DB) *GormPatientRepository {
	return &GormPatientRepository{db: db}
}

func (r *GormPatientRepository) Create(patient *entities.Patient) error {
	return r.db.Create(patient).Error
}

func (r *GormPatientRepository) Update(patient *entities.Patient) error {
	return r.db.Save(patient).Error
}

func (r *GormPatientRepository) Delete(patientID uuid.UUID) error {
	return r.db.Delete(&entities.Patient{}, "id = ?", patientID).Error
}

func (r *GormPatientRepository) GetByID(id uuid.UUID) (*entities.Patient, error) {
	var patient entities.Patient
	err := r.db.Where("id = ?", id).First(&patient).Error
	return &patient, err
}

func (r *GormPatientRepository) GetByCPF(cpf string) (*entities.Patient, error) {
	var patient entities.Patient
	err := r.db.Where("cpf = ?", cpf).First(&patient).Error
	return &patient, err
}

func (r *GormPatientRepository) GetBySSN(ssn string) (*entities.Patient, error) {
	var patient entities.Patient
	err := r.db.Where("ssn = ?", ssn).First(&patient).Error
	return &patient, err
}

func (r *GormPatientRepository) GetByName(name string) ([]entities.Patient, error) {
	var patients []entities.Patient
	err := r.db.Where("name LIKE ?", "%"+name+"%").Find(&patients).Error
	return patients, err
}

func (r *GormPatientRepository) GetByDOB(dob time.Time) ([]entities.Patient, error) {
	var patients []entities.Patient
	err := r.db.Where("dob = ?", dob).Find(&patients).Error
	return patients, err
}

func (r *GormPatientRepository) GetAll(organizationID uuid.UUID) ([]entities.Patient, error) {
	var patients []entities.Patient
	err := r.db.Where("organization_id = ?", organizationID).Find(&patients).Error
	return patients, err
}

func (r *GormPatientRepository) GetByDateRange(organizationID uuid.UUID, startDate, endDate time.Time) ([]entities.Patient, error) {
	var patients []entities.Patient
	err := r.db.Where("organization_id = ? AND created_at BETWEEN ? AND ?", organizationID, startDate, endDate).Find(&patients).Error
	return patients, err
}