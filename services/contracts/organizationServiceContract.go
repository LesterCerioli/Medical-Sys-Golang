package contracts

import "github.com/google/uuid"

type OrganizationDTO struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	Address string    `json:"address"`
}
type OrganizationServiceContract interface {
	Create(organization OrganizationDTO) (uuid.UUID, error)

	GetAll() ([]OrganizationDTO, error)

	GetByName(name string) ([]OrganizationDTO, error)

	GetBySubscription(subscriptionID uuid.UUID) ([]OrganizationDTO, error)

	Update(organization OrganizationDTO) error

	Delete(id uuid.UUID) error

	GetByCNPJ(cnpj string) ([]OrganizationDTO, error)

	GetByEIN(ein string) ([]OrganizationDTO, error)
}
