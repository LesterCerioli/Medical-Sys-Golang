package repositories

import (
	"context"

	"medical-sas-api/domain/entities"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OrganizationRepository interface {
	Create(ctx context.Context, organization entities.Organization) (uuid.UUID, error)
	GetAll(ctx context.Context) ([]entities.Organization, error)
	GetByName(ctx context.Context, name string) ([]entities.Organization, error)
	GetByCNPJ(ctx context.Context, cnpj string) (*entities.Organization, error) // Novo método adicionado
	GetByEIN(ctx context.Context, ein string) (*entities.Organization, error)
	GetBySubscription(ctx context.Context, subscriptionID uuid.UUID) ([]entities.Organization, error)
	Update(ctx context.Context, organization entities.Organization) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type OrganizationRepositoryImpl struct {
	db *gorm.DB
}

func NewOrganizationRepository(db *gorm.DB) OrganizationRepository {
	return &OrganizationRepositoryImpl{db: db}
}

func (r *OrganizationRepositoryImpl) Create(ctx context.Context, organization entities.Organization) (uuid.UUID, error) {
	organization.ID = uuid.New() // Gera um novo UUID
	if err := r.db.WithContext(ctx).Create(&organization).Error; err != nil {
		return uuid.Nil, err
	}
	return organization.ID, nil
}

func (r *OrganizationRepositoryImpl) GetAll(ctx context.Context) ([]entities.Organization, error) {
	var organizations []entities.Organization
	if err := r.db.WithContext(ctx).Find(&organizations).Error; err != nil {
		return nil, err
	}
	return organizations, nil
}

func (r *OrganizationRepositoryImpl) GetByName(ctx context.Context, name string) ([]entities.Organization, error) {
	var organizations []entities.Organization
	if err := r.db.WithContext(ctx).Where("name = ?", name).Find(&organizations).Error; err != nil {
		return nil, err
	}
	return organizations, nil
}

func (r *OrganizationRepositoryImpl) GetByCNPJ(ctx context.Context, cnpj string) (*entities.Organization, error) {
	var organization entities.Organization
	if err := r.db.WithContext(ctx).Where("cnpj = ?", cnpj).First(&organization).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &organization, nil
}
func (r *OrganizationRepositoryImpl) GetByEIN(ctx context.Context, ein string) (*entities.Organization, error) {
	var organization entities.Organization
	if err := r.db.WithContext(ctx).Where("ein = ?", ein).First(&organization).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &organization, nil
}

func (r *OrganizationRepositoryImpl) GetBySubscription(ctx context.Context, subscriptionID uuid.UUID) ([]entities.Organization, error) {
	var organizations []entities.Organization
	if err := r.db.WithContext(ctx).
		Joins("JOIN subscriptions ON subscriptions.organization_id = organizations.id").
		Where("subscriptions.id = ?", subscriptionID).
		Find(&organizations).Error; err != nil {
		return nil, err
	}
	return organizations, nil
}

func (r *OrganizationRepositoryImpl) Update(ctx context.Context, organization entities.Organization) error {
	if err := r.db.WithContext(ctx).Save(&organization).Error; err != nil {
		return err
	}
	return nil
}

func (r *OrganizationRepositoryImpl) Delete(ctx context.Context, id uuid.UUID) error {
	if err := r.db.WithContext(ctx).Delete(&entities.Organization{}, id).Error; err != nil {
		return err
	}
	return nil
}
