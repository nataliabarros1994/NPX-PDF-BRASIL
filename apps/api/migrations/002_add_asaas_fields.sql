-- ===========================================
-- PDF Brasil - Add ASAAS fields to users
-- ===========================================

-- Add ASAAS customer and subscription IDs to users table
ALTER TABLE users ADD COLUMN IF NOT EXISTS asaas_customer_id VARCHAR(255);
ALTER TABLE users ADD COLUMN IF NOT EXISTS asaas_subscription_id VARCHAR(255);

-- Create indexes for faster lookups
CREATE INDEX IF NOT EXISTS idx_users_asaas_customer_id ON users(asaas_customer_id) WHERE asaas_customer_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_users_asaas_subscription_id ON users(asaas_subscription_id) WHERE asaas_subscription_id IS NOT NULL;
