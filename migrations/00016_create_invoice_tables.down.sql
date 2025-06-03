-- migrations/00016_create_invoice_tables.down.sql

BEGIN;

DROP TABLE IF EXISTS invoice_list_details;
DROP TABLE IF EXISTS invoice_line_items;
DROP TABLE IF EXISTS invoices;

COMMIT;
