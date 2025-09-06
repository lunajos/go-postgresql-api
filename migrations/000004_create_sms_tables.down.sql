-- Drop indexes
DROP INDEX IF EXISTS idx_sms_inbound_messages_received_at;
DROP INDEX IF EXISTS idx_sms_inbound_messages_from_number;
DROP INDEX IF EXISTS idx_sms_delivery_reports_sms_id;
DROP INDEX IF EXISTS idx_sms_messages_created_at;
DROP INDEX IF EXISTS idx_sms_messages_status;
DROP INDEX IF EXISTS idx_sms_messages_from_number;
DROP INDEX IF EXISTS idx_sms_messages_to_number;
DROP INDEX IF EXISTS idx_sms_messages_user_id;

-- Drop tables
DROP TABLE IF EXISTS sms_inbound_messages;
DROP TABLE IF EXISTS sms_delivery_reports;
DROP TABLE IF EXISTS sms_messages;
