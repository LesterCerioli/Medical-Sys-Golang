package repositories_test

import (
	"context"
	"medical-sas-api/domain/entities"
	"medical-sas-api/domain/repositories/contracts"
	"medical-sas-api/infra/repositories"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type GormChargeRepositoryTestSuite struct {
	suite.Suite
	repo       contracts.ChargeRepositoryContract
	mockDB     *gorm.DB
	ctx        context.Context
	testCharge *entities.Charge
}

func (suite *GormChargeRepositoryTestSuite) SetupTest() {

	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		suite.T().Fatalf("Failed to connect to database: %v", err)
	}

	err = db.AutoMigrate(&repositories.GormCharge{})
	if err != nil {
		suite.T().Fatalf("Failed to migrate database: %v", err)
	}

	suite.mockDB = db
	suite.repo = repositories.NewGormChargeRepository(db)
	suite.ctx = context.Background()

	orgID := uuid.New()
	desc := "Test charge"
	suite.testCharge = &entities.Charge{
		ID:             uuid.New(),
		Amount:         100.50,
		Currency:       "USD",
		Description:    &desc,
		Organization:   "Test Org",
		OrganizationID: orgID,
		PaymentMethod:  "card",
		Status:         entities.Pending,
	}
}

func (suite *GormChargeRepositoryTestSuite) TearDownTest() {
	// Clean up database
	suite.mockDB.Exec("DELETE FROM charges")
}

func TestGormChargeRepositorySuite(t *testing.T) {
	suite.Run(t, new(GormChargeRepositoryTestSuite))
}

func (suite *GormChargeRepositoryTestSuite) TestCreate() {
	createdCharge, err := suite.repo.Create(suite.ctx, suite.testCharge)
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), createdCharge)
	assert.Equal(suite.T(), suite.testCharge.ID, createdCharge.ID)
	assert.False(suite.T(), createdCharge.CreatedAt.IsZero())
	assert.False(suite.T(), createdCharge.UpdatedAt.IsZero())

	_, err = suite.repo.Create(suite.ctx, suite.testCharge)
	assert.Error(suite.T(), err)
}

func (suite *GormChargeRepositoryTestSuite) TestFindByID() {

	createdCharge, err := suite.repo.Create(suite.ctx, suite.testCharge)
	assert.NoError(suite.T(), err)

	// Test found
	foundCharge, err := suite.repo.FindByID(suite.ctx, createdCharge.ID.String())
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), createdCharge.ID, foundCharge.ID)

	// Test not found
	nonExistentID := uuid.New().String()
	notFoundCharge, err := suite.repo.FindByID(suite.ctx, nonExistentID)
	assert.NoError(suite.T(), err)
	assert.Nil(suite.T(), notFoundCharge)

	// Test invalid UUID
	_, err = suite.repo.FindByID(suite.ctx, "invalid-uuid")
	assert.Error(suite.T(), err)
}

func (suite *GormChargeRepositoryTestSuite) TestUpdate() {

	createdCharge, err := suite.repo.Create(suite.ctx, suite.testCharge)
	assert.NoError(suite.T(), err)

	// Update the charge
	newDesc := "Updated description"
	createdCharge.Description = &newDesc
	createdCharge.Status = entities.Succeeded

	updatedCharge, err := suite.repo.Update(suite.ctx, createdCharge)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), newDesc, *updatedCharge.Description)
	assert.Equal(suite.T(), entities.Succeeded, updatedCharge.Status)
	assert.True(suite.T(), updatedCharge.UpdatedAt.After(createdCharge.UpdatedAt))

	// Test update non-existent charge
	nonExistentCharge := &entities.Charge{
		ID: uuid.New(),
	}
	_, err = suite.repo.Update(suite.ctx, nonExistentCharge)
	assert.Error(suite.T(), err)
}

func (suite *GormChargeRepositoryTestSuite) TestGetByStatus() {

	pendingCharge := suite.testCharge
	succeededCharge := &entities.Charge{
		ID:             uuid.New(),
		Amount:         200.75,
		Currency:       "USD",
		Organization:   "Test Org",
		OrganizationID: uuid.New(),
		PaymentMethod:  "card",
		Status:         entities.Succeeded,
	}

	_, err := suite.repo.Create(suite.ctx, pendingCharge)
	assert.NoError(suite.T(), err)
	_, err = suite.repo.Create(suite.ctx, succeededCharge)
	assert.NoError(suite.T(), err)

	pendingCharges, err := suite.repo.GetByStatus(suite.ctx, entities.Pending)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), pendingCharges, 1)
	assert.Equal(suite.T(), entities.Pending, pendingCharges[0].Status)

	succeededCharges, err := suite.repo.GetByStatus(suite.ctx, entities.Succeeded)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), succeededCharges, 1)
	assert.Equal(suite.T(), entities.Succeeded, succeededCharges[0].Status)

	failedCharges, err := suite.repo.GetByStatus(suite.ctx, entities.Failed)
	assert.NoError(suite.T(), err)
	assert.Empty(suite.T(), failedCharges)
}

func (suite *GormChargeRepositoryTestSuite) TestFindByCreatedAt() {
	now := time.Now()
	yesterday := now.AddDate(0, 0, -1)
	tomorrow := now.AddDate(0, 0, 1)

	charge1 := suite.testCharge
	charge1.ID = uuid.New()
	charge1.CreatedAt = yesterday

	charge2 := &entities.Charge{
		ID:             uuid.New(),
		Amount:         200.75,
		Currency:       "USD",
		Organization:   "Test Org",
		OrganizationID: uuid.New(),
		PaymentMethod:  "card",
		Status:         entities.Succeeded,
		CreatedAt:      now,
	}

	_, err := suite.repo.Create(suite.ctx, charge1)
	assert.NoError(suite.T(), err)
	_, err = suite.repo.Create(suite.ctx, charge2)
	assert.NoError(suite.T(), err)

	charges, err := suite.repo.FindByCreatedAt(suite.ctx, yesterday.Add(-1*time.Hour), tomorrow)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), charges, 2)

	charges, err = suite.repo.FindByCreatedAt(suite.ctx, now.Add(-1*time.Minute), tomorrow)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), charges, 1)
	assert.Equal(suite.T(), charge2.ID, charges[0].ID)

	charges, err = suite.repo.FindByCreatedAt(suite.ctx, tomorrow, tomorrow.AddDate(0, 0, 1))
	assert.NoError(suite.T(), err)
	assert.Empty(suite.T(), charges)
}

func (suite *GormChargeRepositoryTestSuite) TestFindByUpdatedAt() {
	now := time.Now()
	yesterday := now.AddDate(0, 0, -1)
	tomorrow := now.AddDate(0, 0, 1)

	charge1 := suite.testCharge
	charge1.ID = uuid.New()
	charge1.UpdatedAt = yesterday

	charge2 := &entities.Charge{
		ID:             uuid.New(),
		Amount:         200.75,
		Currency:       "USD",
		Organization:   "Test Org",
		OrganizationID: uuid.New(),
		PaymentMethod:  "card",
		Status:         entities.Succeeded,
		UpdatedAt:      now,
	}

	_, err := suite.repo.Create(suite.ctx, charge1)
	assert.NoError(suite.T(), err)
	_, err = suite.repo.Create(suite.ctx, charge2)
	assert.NoError(suite.T(), err)

	charges, err := suite.repo.FindByUpdatedAt(suite.ctx, yesterday.Add(-1*time.Hour), tomorrow)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), charges, 2)

	charges, err = suite.repo.FindByUpdatedAt(suite.ctx, now.Add(-1*time.Minute), tomorrow)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), charges, 1)
	assert.Equal(suite.T(), charge2.ID, charges[0].ID)

	charges, err = suite.repo.FindByUpdatedAt(suite.ctx, tomorrow, tomorrow.AddDate(0, 0, 1))
	assert.NoError(suite.T(), err)
	assert.Empty(suite.T(), charges)
}
