package implementations

import (
	"database/sql"
	domain "medical-sas-api/domain/dtos"
	"medical-sas-api/domain/entities"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OrganizationServiceImpl struct {
	DB *sql.DB
}

func NewOrganizationService(db *gorm.DB) *OrganizationServiceImpl {
	return &OrganizationServiceImpl{DB: db}
}

// CREATE: Cria uma nova organização
func (s *OrganizationServiceImpl) Create(dto domain.OrganizationDTO) (uuid.UUID, error) {
	organization := entities.Organization{
		ID:        uuid.New(),
		Name:      dto.Name,
		Address:   dto.Address,
		CNPJ:      dto.CNPJ,
		EIN:       dto.EIN,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	query := `
		INSERT INTO organizations 
			(id, name, address, cnpj, ein, created_at, updated_at) 
		VALUES ($1, $2, $3, $4, $5, $6, $7)`

	_, err := s.DB.Exec(
		query,
		organization.ID,
		organization.Name,
		organization.Address,
		organization.CNPJ,
		organization.EIN,
		organization.CreatedAt,
		organization.UpdatedAt,
	)

	if err != nil {
		return uuid.Nil, err
	}

	return organization.ID, nil
}

// GET ALL: Lista todas as organizações (soft delete)
func (s *OrganizationServiceImpl) GetAll() ([]domain.OrganizationDTO, error) {
	query := `
		SELECT id, name, address, cnpj, ein, created_at, updated_at 
		FROM organizations 
		WHERE deleted_at IS NULL`

	rows, err := s.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var dtos []domain.OrganizationDTO
	for rows.Next() {
		var org entities.Organization
		if err := rows.Scan(
			&org.ID,
			&org.Name,
			&org.Address,
			&org.CNPJ,
			&org.EIN,
			&org.CreatedAt,
			&org.UpdatedAt,
		); err != nil {
			return nil, err
		}

		dtos = append(dtos, domain.OrganizationDTO{
			ID:        org.ID,
			Name:      org.Name,
			Address:   org.Address,
			CNPJ:      org.CNPJ,
			EIN:       org.EIN,
			CreatedAt: org.CreatedAt,
			UpdatedAt: org.UpdatedAt,
		})
	}

	return dtos, nil
}

// UPDATE: Atualiza uma organização existente
func (s *OrganizationServiceImpl) Update(dto domain.OrganizationDTO) error {
	query := `
		UPDATE organizations 
		SET name = $1, address = $2, cnpj = $3, ein = $4, updated_at = $5 
		WHERE id = $6`

	_, err := s.DB.Exec(
		query,
		dto.Name,
		dto.Address,
		dto.CNPJ,
		dto.EIN,
		time.Now().UTC(),
		dto.ID,
	)

	return err
}

// GET BY CNPJ: Busca organização por CNPJ (retorno completo)
func (s *OrganizationServiceImpl) GetByCNPJ(cnpj string) ([]domain.OrganizationDTO, error) {
	query := `
		SELECT id, name, address, cnpj, ein, created_at, updated_at 
		FROM organizations 
		WHERE cnpj = $1 AND deleted_at IS NULL`

	rows, err := s.DB.Query(query, cnpj)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var dtos []domain.OrganizationDTO
	for rows.Next() {
		var org entities.Organization
		if err := rows.Scan(
			&org.ID,
			&org.Name,
			&org.Address,
			&org.CNPJ,
			&org.EIN,
			&org.CreatedAt,
			&org.UpdatedAt,
		); err != nil {
			return nil, err
		}

		dtos = append(dtos, domain.OrganizationDTO{
			ID:        org.ID,
			Name:      org.Name,
			Address:   org.Address,
			CNPJ:      org.CNPJ,
			EIN:       org.EIN,
			CreatedAt: org.CreatedAt,
			UpdatedAt: org.UpdatedAt,
		})
	}

	return dtos, nil
}

// DELETE: Soft delete de uma organização
func (s *OrganizationServiceImpl) Delete(id uuid.UUID) error {
	query := `
		UPDATE organizations 
		SET deleted_at = $1 
		WHERE id = $2`

	_, err := s.DB.Exec(query, time.Now().UTC(), id)
	return err
}
