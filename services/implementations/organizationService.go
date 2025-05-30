package implementations

import (
	"medical-sas-api/domain/entities"
	"medical-sas-api/services/contracts"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OrganizationServiceImpl struct {
	DB *gorm.DB
}

var _ contracts.OrganizationServiceContract = &OrganizationServiceImpl{}

func NewOrganizationService(db *gorm.DB) contracts.OrganizationServiceContract {
	return &OrganizationServiceImpl{DB: db}
}
func (s *OrganizationServiceImpl) Create(dto contracts.OrganizationDTO) (uuid.UUID, error) {
	organization := entities.Organization{
		ID:        uuid.New(),
		Name:      dto.Name,
		Address:   dto.Address,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err := s.DB.Create(&organization).Error
	if err != nil {
		return uuid.Nil, err
	}

	return organization.ID, nil
}
func (s *OrganizationServiceImpl) GetAll() ([]contracts.OrganizationDTO, error) {
	var organizations []entities.Organization
	if err := s.DB.Find(&organizations).Error; err != nil {
		return nil, err
	}

	var dtos []contracts.OrganizationDTO
	for _, org := range organizations {
		dtos = append(dtos, contracts.OrganizationDTO{
			ID:      org.ID,
			Name:    org.Name,
			Address: org.Address,
		})
	}
	return dtos, nil
}
func (s *OrganizationServiceImpl) GetByName(name string) ([]contracts.OrganizationDTO, error) {
	var organizations []entities.Organization
	if err := s.DB.Where("name = ?", name).Find(&organizations).Error; err != nil {
		return nil, err
	}

	var dtos []contracts.OrganizationDTO
	for _, org := range organizations {
		dtos = append(dtos, contracts.OrganizationDTO{
			ID:      org.ID,
			Name:    org.Name,
			Address: org.Address,
		})
	}
	return dtos, nil
}
func (s *OrganizationServiceImpl) GetBySubscription(subscriptionID uuid.UUID) ([]contracts.OrganizationDTO, error) {
	var organizations []entities.Organization
	if err := s.DB.Joins("JOIN subscriptions ON subscriptions.organization_id = organizations.id").
		Where("subscriptions.id = ?", subscriptionID).Find(&organizations).Error; err != nil {
		return nil, err
	}

	var dtos []contracts.OrganizationDTO
	for _, org := range organizations {
		dtos = append(dtos, contracts.OrganizationDTO{
			ID:      org.ID,
			Name:    org.Name,
			Address: org.Address,
		})
	}
	return dtos, nil
}
func (s *OrganizationServiceImpl) Update(dto contracts.OrganizationDTO) error {
	organization := entities.Organization{
		ID:        dto.ID,
		Name:      dto.Name,
		Address:   dto.Address,
		UpdatedAt: time.Now(),
	}
	return s.DB.Save(&organization).Error
}
func (s *OrganizationServiceImpl) Delete(id uuid.UUID) error {
	return s.DB.Delete(&entities.Organization{}, id).Error
}
func (s *OrganizationServiceImpl) GetByCNPJ(cnpj string) ([]contracts.OrganizationDTO, error) {
	var organizations []entities.Organization
	if err := s.DB.Where("cnpj = ?", cnpj).Find(&organizations).Error; err != nil {
		return nil, err
	}

	var dtos []contracts.OrganizationDTO
	for _, org := range organizations {
		dtos = append(dtos, contracts.OrganizationDTO{
			ID:      org.ID,
			Name:    org.Name,
			Address: org.Address,
		})
	}
	return dtos, nil
}
func (s *OrganizationServiceImpl) GetByEIN(ein string) ([]contracts.OrganizationDTO, error) {
	var organizations []entities.Organization
	if err := s.DB.Where("ein = ?", ein).Find(&organizations).Error; err != nil {
		return nil, err
	}

	var dtos []contracts.OrganizationDTO
	for _, org := range organizations {
		dtos = append(dtos, contracts.OrganizationDTO{
			ID:      org.ID,
			Name:    org.Name,
			Address: org.Address,
		})
	}
	return dtos, nil
}
