package contracts

import "context"

type StripeChargeServiceContract interface {
	CreateCharge(ctx context.Context, amount int64, currency, source, description string) (map[string]interface{}, error)

	RetrieveCharge(ctx context.Context, chargeID string) (map[string]interface{}, error)

	UpdateCharge(ctx context.Context, chargeID string, updateData map[string]string) (map[string]interface{}, error)

	ListAllCharges(ctx context.Context, params map[string]string) (map[string]interface{}, error)

	CaptureCharge(ctx context.Context, chargeID string, params map[string]interface{}) (map[string]interface{}, error)

	SearchCharges(ctx context.Context, query string, paginationParams map[string]string) (map[string]interface{}, error)

	RefundCharge(ctx context.Context, chargeID string, amount int64) (map[string]interface{}, error)
}
