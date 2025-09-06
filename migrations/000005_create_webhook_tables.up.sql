-- Create webhook configurations table
CREATE TABLE IF NOT EXISTS webhook_configurations (
    id SERIAL PRIMARY KEY,
    user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    event_type VARCHAR(50) NOT NULL, -- e.g., 'delivery_report', 'inbound_message'
    url VARCHAR(255) NOT NULL,
    secret VARCHAR(255), -- For webhook signature verification
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, name)
);

-- Add webhook_id to sms_messages table
ALTER TABLE sms_messages ADD COLUMN IF NOT EXISTS webhook_id INTEGER REFERENCES webhook_configurations(id);

-- Create webhook delivery attempts table for retry logic
CREATE TABLE IF NOT EXISTS webhook_delivery_attempts (
    id SERIAL PRIMARY KEY,
    webhook_id INTEGER NOT NULL REFERENCES webhook_configurations(id) ON DELETE CASCADE,
    sms_id INTEGER REFERENCES sms_messages(id) ON DELETE CASCADE,
    delivery_report_id INTEGER REFERENCES sms_delivery_reports(id) ON DELETE CASCADE,
    inbound_message_id INTEGER REFERENCES sms_inbound_messages(id) ON DELETE CASCADE,
    payload JSONB NOT NULL,
    status VARCHAR(50) NOT NULL, -- 'pending', 'success', 'failed'
    status_code INTEGER, -- HTTP status code
    response_body TEXT,
    error_message TEXT,
    attempt_count INTEGER NOT NULL DEFAULT 0,
    next_attempt_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    CHECK (
        (sms_id IS NOT NULL AND delivery_report_id IS NULL AND inbound_message_id IS NULL) OR
        (sms_id IS NULL AND delivery_report_id IS NOT NULL AND inbound_message_id IS NULL) OR
        (sms_id IS NULL AND delivery_report_id IS NULL AND inbound_message_id IS NOT NULL)
    )
);

-- Create indexes for performance
CREATE INDEX IF NOT EXISTS idx_webhook_configurations_user_id ON webhook_configurations(user_id);
CREATE INDEX IF NOT EXISTS idx_webhook_configurations_event_type ON webhook_configurations(event_type);
CREATE INDEX IF NOT EXISTS idx_webhook_delivery_attempts_webhook_id ON webhook_delivery_attempts(webhook_id);
CREATE INDEX IF NOT EXISTS idx_webhook_delivery_attempts_status ON webhook_delivery_attempts(status);
CREATE INDEX IF NOT EXISTS idx_webhook_delivery_attempts_next_attempt_at ON webhook_delivery_attempts(next_attempt_at);
CREATE INDEX IF NOT EXISTS idx_sms_messages_webhook_id ON sms_messages(webhook_id);
