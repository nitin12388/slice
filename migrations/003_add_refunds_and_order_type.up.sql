-- Add refunds table and update orders table with type and parent_order_id

-- Ensure uuid extension exists
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Refund status enum
CREATE TYPE refund_status AS ENUM (
    'SUCCESS',
    'FAILURE',
    'PENDING'
);

-- Order type enum
CREATE TYPE order_type AS ENUM (
    'DELIVERY',
    'RETURN'
);

-- Refunds table
CREATE TABLE IF NOT EXISTS refunds (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    amount DECIMAL(12, 2) NOT NULL CHECK (amount > 0),
    order_id UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    status refund_status NOT NULL DEFAULT 'PENDING',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Indexes for refunds
CREATE INDEX idx_refunds_order_id ON refunds(order_id);
CREATE INDEX idx_refunds_status ON refunds(status);
CREATE INDEX idx_refunds_created_at ON refunds(created_at);

-- Add type and parent_order_id columns to orders table
ALTER TABLE orders 
    ADD COLUMN IF NOT EXISTS type order_type NOT NULL DEFAULT 'DELIVERY',
    ADD COLUMN IF NOT EXISTS parent_order_id UUID REFERENCES orders(id) ON DELETE SET NULL;

-- Index for parent_order_id lookups
CREATE INDEX IF NOT EXISTS idx_orders_parent_order_id ON orders(parent_order_id);
CREATE INDEX IF NOT EXISTS idx_orders_type ON orders(type);

