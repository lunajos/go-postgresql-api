-- Create SMS messages table for outgoing messages
CREATE TABLE IF NOT EXISTS sms_messages (
    id SERIAL PRIMARY KEY,
    external_id VARCHAR(255), -- ID from Sinch or other provider
    user_id INTEGER REFERENCES users(id) ON DELETE SET NULL, -- Who sent it (can be NULL for system messages)
    to_number VARCHAR(50) NOT NULL, -- Recipient phone number
    from_number VARCHAR(50) NOT NULL, -- Sender phone number or ID
    message_body TEXT NOT NULL, -- Message content
    provider VARCHAR(50) NOT NULL, -- SMS provider (e.g., 'sinch')
    status VARCHAR(50) NOT NULL DEFAULT 'pending', -- Message status (pending, sent, delivered, failed)
    error_message TEXT, -- Error message if failed
    sent_at TIMESTAMP WITH TIME ZONE, -- When the message was sent
    delivered_at TIMESTAMP WITH TIME ZONE, -- When the message was delivered
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Create SMS delivery reports table
CREATE TABLE IF NOT EXISTS sms_delivery_reports (
    id SERIAL PRIMARY KEY,
    sms_id INTEGER NOT NULL REFERENCES sms_messages(id) ON DELETE CASCADE,
    external_id VARCHAR(255) NOT NULL, -- ID from Sinch or other provider
    status VARCHAR(50) NOT NULL, -- Delivery status (delivered, failed, etc.)
    error_code VARCHAR(50), -- Error code if failed
    error_message TEXT, -- Error message if failed
    received_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Create SMS inbound messages table
CREATE TABLE IF NOT EXISTS sms_inbound_messages (
    id SERIAL PRIMARY KEY,
    external_id VARCHAR(255), -- ID from Sinch or other provider
    from_number VARCHAR(50) NOT NULL, -- Sender phone number
    to_number VARCHAR(50) NOT NULL, -- Recipient phone number (your number)
    message_body TEXT NOT NULL, -- Message content
    provider VARCHAR(50) NOT NULL, -- SMS provider (e.g., 'sinch')
    received_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Create indexes for performance
CREATE INDEX IF NOT EXISTS idx_sms_messages_user_id ON sms_messages(user_id);
CREATE INDEX IF NOT EXISTS idx_sms_messages_to_number ON sms_messages(to_number);
CREATE INDEX IF NOT EXISTS idx_sms_messages_from_number ON sms_messages(from_number);
CREATE INDEX IF NOT EXISTS idx_sms_messages_status ON sms_messages(status);
CREATE INDEX IF NOT EXISTS idx_sms_messages_created_at ON sms_messages(created_at);
CREATE INDEX IF NOT EXISTS idx_sms_delivery_reports_sms_id ON sms_delivery_reports(sms_id);
CREATE INDEX IF NOT EXISTS idx_sms_inbound_messages_from_number ON sms_inbound_messages(from_number);
CREATE INDEX IF NOT EXISTS idx_sms_inbound_messages_received_at ON sms_inbound_messages(received_at);
