package stripeclient

import (
	"errors"
	"os"

	"github.com/stripe/stripe-go/v76"
	"github.com/stripe/stripe-go/v76/client"
)

// Client wraps the official Stripe API client.
type Client struct {
	api *client.API
}

// NewClient creates a new Stripe client wrapper.
// It initializes the Stripe API client using the STRIPE_API_KEY environment variable.
func NewClient() (*Client, error) {
	apiKey := os.Getenv("STRIPE_API_KEY")
	if apiKey == "" {
		// In a real app, you might return an error or have a more robust config system
		// For now, we'll let stripe-go handle the empty key if it needs to,
		// or the service using this client can check.
		// Alternatively, return an error:
		return nil, errors.New("STRIPE_API_KEY not set")
	}

	sc := &client.API{}
	sc.Init(apiKey, nil) // Initialize the Stripe client

	return &Client{api: sc}, nil
}

// API returns the underlying Stripe client.API object for direct use.
// Specific methods for invoices can be added here later if desired,
// e.g., func (c *Client) CreateInvoice(params *stripe.InvoiceParams) (*stripe.Invoice, error)
func (c *Client) API() *client.API {
	return c.api
}
