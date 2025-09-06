-- Drop indexes
DROP INDEX IF EXISTS idx_sms_messages_webhook_id;
DROP INDEX IF EXISTS idx_webhook_delivery_attempts_next_attempt_at;
DROP INDEX IF EXISTS idx_webhook_delivery_attempts_status;
DROP INDEX IF EXISTS idx_webhook_delivery_attempts_webhook_id;
DROP INDEX IF EXISTS idx_webhook_configurations_event_type;
DROP INDEX IF EXISTS idx_webhook_configurations_user_id;

-- Drop webhook_id column from sms_messages
ALTER TABLE sms_messages DROP COLUMN IF EXISTS webhook_id;

-- Drop tables
DROP TABLE IF EXISTS webhook_delivery_attempts;
DROP TABLE IF EXISTS webhook_configurations;
