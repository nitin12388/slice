-- Rollback migration for refunds table and order type changes

-- Drop refunds table
DROP TABLE IF EXISTS refunds;

-- Drop refund status enum
DROP TYPE IF EXISTS refund_status;

-- Remove columns from orders table
ALTER TABLE orders 
    DROP COLUMN IF EXISTS parent_order_id,
    DROP COLUMN IF EXISTS type;

-- Drop order type enum
DROP TYPE IF EXISTS order_type;

-- Drop indexes
DROP INDEX IF EXISTS idx_orders_parent_order_id;
DROP INDEX IF EXISTS idx_orders_type;

