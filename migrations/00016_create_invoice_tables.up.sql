-- migrations/00016_create_invoice_tables.up.sql

BEGIN;

-- Main Invoices Table
CREATE TABLE IF NOT EXISTS invoices (
    id TEXT PRIMARY KEY,
    object TEXT,
    account_country TEXT,
    account_name TEXT,
    account_tax_ids TEXT[],
    amount_due BIGINT NOT NULL,
    amount_paid BIGINT NOT NULL,
    -- Assuming amount_overpaid is a calculated field or specific use case not directly in Stripe's core Invoice object, adding as per request.
    -- If it's purely derived (amount_paid - amount_due when positive), it might not need to be stored.
    -- For now, adding as specified.
    amount_overpaid BIGINT DEFAULT 0 NOT NULL,
    amount_remaining BIGINT NOT NULL,
    amount_shipping BIGINT DEFAULT 0 NOT NULL,
    application TEXT,
    attempt_count INTEGER DEFAULT 0 NOT NULL,
    attempted BOOLEAN DEFAULT FALSE NOT NULL,
    auto_advance BOOLEAN, -- Nullable as per Stripe docs, can be true, false, or null (for using subscription default)
    billing_reason TEXT,
    collection_method TEXT,
    created BIGINT NOT NULL,
    currency TEXT NOT NULL,
    custom_fields JSONB,
    customer_id TEXT,
    customer_address JSONB,
    customer_email TEXT,
    customer_name TEXT,
    customer_phone TEXT,
    customer_shipping JSONB,
    customer_tax_exempt TEXT,
    customer_tax_ids JSONB,
    default_payment_method_id TEXT,
    default_source_id TEXT,
    default_tax_rates_ids TEXT[],
    description TEXT,
    discounts JSONB, -- Array of Discount objects or their IDs
    due_date BIGINT,
    ending_balance BIGINT,
    footer TEXT,
    from_invoice_id TEXT, -- ID of the invoice this invoice was created from (action: 'revision' or 'clone')
    -- from_invoice_action TEXT, -- Implicit from from_invoice content in Stripe, can be added if needed explicitly
    hosted_invoice_url TEXT,
    invoice_pdf TEXT,
    last_finalization_error JSONB,
    latest_revision_id TEXT,
    livemode BOOLEAN NOT NULL,
    metadata JSONB,
    next_payment_attempt BIGINT,
    number TEXT,
    on_behalf_of_id TEXT,
    parent_invoice_id TEXT, -- Not a standard Stripe field, but included as requested. Stripe uses 'from_invoice' for revisions.
    payment_settings_payment_method_options JSONB,
    payment_settings_payment_method_types TEXT[],
    period_end BIGINT NOT NULL,
    period_start BIGINT NOT NULL,
    post_payment_credit_notes_amount BIGINT DEFAULT 0 NOT NULL,
    pre_payment_credit_notes_amount BIGINT DEFAULT 0 NOT NULL,
    receipt_number TEXT,
    shipping_cost JSONB,
    shipping_details JSONB,
    starting_balance BIGINT NOT NULL, -- Stripe field, usually 0 unless it's a revision
    statement_descriptor TEXT,
    status TEXT,
    status_transitions_finalized_at BIGINT,
    status_transitions_marked_uncollectible_at BIGINT,
    status_transitions_paid_at BIGINT,
    status_transitions_voided_at BIGINT,
    subscription_id TEXT,
    subtotal BIGINT NOT NULL,
    subtotal_excluding_tax BIGINT,
    test_clock_id TEXT,
    total BIGINT NOT NULL,
    total_discount_amounts JSONB,
    total_excluding_tax BIGINT,
    total_tax_amounts JSONB,
    webhooks_delivered_at BIGINT,
    automatic_tax_enabled BOOLEAN NOT NULL,
    automatic_tax_liability JSONB,
    automatic_tax_status TEXT,
    issuer_type TEXT, -- 'self', 'customer', 'account' (Stripe uses 'account' for connected accounts)
    issuer_user_id TEXT, -- Not a standard Stripe issuer field, specific to local app logic
    issuer_organization_id TEXT -- Not a standard Stripe issuer field, specific to local app logic
    -- issuer_account_id TEXT -- If issuer_type is 'account', this would be the Stripe connected account ID
);

-- Indexes for invoices table
CREATE INDEX IF NOT EXISTS idx_invoices_customer_id ON invoices(customer_id);
CREATE INDEX IF NOT EXISTS idx_invoices_subscription_id ON invoices(subscription_id);
CREATE INDEX IF NOT EXISTS idx_invoices_status ON invoices(status);
CREATE INDEX IF NOT EXISTS idx_invoices_created ON invoices(created);
CREATE INDEX IF NOT EXISTS idx_invoices_due_date ON invoices(due_date);


-- Invoice Line Items Table
CREATE TABLE IF NOT EXISTS invoice_line_items (
    id TEXT PRIMARY KEY,
    invoice_id TEXT NOT NULL REFERENCES invoices(id) ON DELETE CASCADE,
    object TEXT NOT NULL DEFAULT 'line_item',
    amount BIGINT NOT NULL,
    amount_excluding_tax BIGINT,
    currency TEXT NOT NULL,
    description TEXT,
    discountable BOOLEAN NOT NULL,
    discounts JSONB, -- Array of Discount objects or their IDs applied to this line item
    livemode BOOLEAN NOT NULL,
    metadata JSONB,
    period_start BIGINT NOT NULL,
    period_end BIGINT NOT NULL,
    price_id TEXT, -- ID of the Price object
    proration BOOLEAN NOT NULL,
    proration_details JSONB,
    quantity BIGINT,
    subscription_id TEXT, -- ID of the Subscription, if this line item is for a subscription
    subscription_item_id TEXT, -- ID of the SubscriptionItem, if this line item is for a subscription
    tax_amounts JSONB, -- Array of TaxAmount objects
    tax_rates JSONB, -- Array of TaxRate objects
    type TEXT NOT NULL, -- 'invoiceitem' or 'subscription'
    unit_amount_excluding_tax TEXT -- Decimal string
);

-- Indexes for invoice_line_items table
CREATE INDEX IF NOT EXISTS idx_invoice_line_items_invoice_id ON invoice_line_items(invoice_id);
CREATE INDEX IF NOT EXISTS idx_invoice_line_items_subscription_id ON invoice_line_items(subscription_id);
CREATE INDEX IF NOT EXISTS idx_invoice_line_items_price_id ON invoice_line_items(price_id);
CREATE INDEX IF NOT EXISTS idx_invoice_line_items_type ON invoice_line_items(type);


-- Invoice List Details Table (for metadata about the line items collection)
CREATE TABLE IF NOT EXISTS invoice_list_details (
    invoice_id TEXT PRIMARY KEY REFERENCES invoices(id) ON DELETE CASCADE,
    object TEXT NOT NULL DEFAULT 'list',
    has_more BOOLEAN NOT NULL,
    total_count INTEGER NOT NULL, -- total_count for line items, usually matches number of invoice_line_items for this invoice_id
    url TEXT
);

COMMIT;
