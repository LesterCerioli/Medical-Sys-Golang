package repositories

type OrganizationRepository interfacw {
	Create(ctx context.Context, organization entities.Organization) (uuid.UUID, error)

	
	GetByID(ctx context.Context, id uuid.UUID) (*entities.Organization, error)

	
	GetAll(ctx context.Context) ([]entities.Organization, error)

	
	GetByName(ctx context.Context, name string) ([]entities.Organization, error)

	
	GetBySubscription(ctx context.Context, subscriptionID uuid.UUID) ([]entities.Organization, error)

	
	Update(ctx context.Context, organization entities.Organization) error

	
	Delete(ctx context.Context, id uuid.UUID) error





}