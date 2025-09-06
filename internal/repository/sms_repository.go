package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/raging-racoons/api/internal/models"
)

// SMSRepository handles database operations for SMS messages
type SMSRepository struct {
	db *sql.DB
}

// NewSMSRepository creates a new SMS repository
func NewSMSRepository(db *sql.DB) *SMSRepository {
	return &SMSRepository{
		db: db,
	}
}

// CreateSMSMessage stores a new SMS message in the database
func (r *SMSRepository) CreateSMSMessage(ctx context.Context, message *models.SMS) error {
	query := `
		INSERT INTO sms_messages (
			external_id, user_id, to_number, from_number, message_body, 
			provider, status, error_message, sent_at, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
		) RETURNING id
	`

	var id int
	err := r.db.QueryRowContext(
		ctx,
		query,
		message.ID,                // external_id
		nil,                       // user_id (can be updated later)
		message.To,                // to_number
		message.From,              // from_number
		message.Message,           // message_body
		"sinch",                   // provider
		message.Status,            // status
		message.ErrorMessage,      // error_message
		time.Now(),                // sent_at
		time.Now(),                // created_at
		time.Now(),                // updated_at
	).Scan(&id)

	if err != nil {
		return fmt.Errorf("failed to create SMS message: %w", err)
	}

	return nil
}

// UpdateSMSStatus updates the status of an SMS message
func (r *SMSRepository) UpdateSMSStatus(ctx context.Context, externalID string, status string, errorMessage *string) error {
	query := `
		UPDATE sms_messages 
		SET status = $1, error_message = $2, updated_at = $3
		WHERE external_id = $4
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		status,
		errorMessage,
		time.Now(),
		externalID,
	)

	if err != nil {
		return fmt.Errorf("failed to update SMS status: %w", err)
	}

	return nil
}

// CreateDeliveryReport stores a delivery report in the database
func (r *SMSRepository) CreateDeliveryReport(ctx context.Context, externalID string, status string, errorCode, errorMessage *string) error {
	// First, find the SMS message ID
	var smsID int
	err := r.db.QueryRowContext(
		ctx,
		"SELECT id FROM sms_messages WHERE external_id = $1",
		externalID,
	).Scan(&smsID)

	if err != nil {
		return fmt.Errorf("failed to find SMS message: %w", err)
	}

	// Then insert the delivery report
	query := `
		INSERT INTO sms_delivery_reports (
			sms_id, external_id, status, error_code, error_message, received_at
		) VALUES (
			$1, $2, $3, $4, $5, $6
		)
	`

	_, err = r.db.ExecContext(
		ctx,
		query,
		smsID,
		externalID,
		status,
		errorCode,
		errorMessage,
		time.Now(),
	)

	if err != nil {
		return fmt.Errorf("failed to create delivery report: %w", err)
	}

	// Also update the SMS message status
	updateQuery := `
		UPDATE sms_messages 
		SET status = $1, error_message = $2, updated_at = $3
	`

	if status == models.SMSStatusDelivered {
		updateQuery += ", delivered_at = $4"
	} else if status == models.SMSStatusFailed {
		updateQuery += ", failed_at = $4"
	}

	updateQuery += " WHERE external_id = $5"

	_, err = r.db.ExecContext(
		ctx,
		updateQuery,
		status,
		errorMessage,
		time.Now(),
		time.Now(), // delivered_at or failed_at
		externalID,
	)

	if err != nil {
		return fmt.Errorf("failed to update SMS status with delivery report: %w", err)
	}

	return nil
}

// CreateInboundMessage stores an inbound SMS message in the database
func (r *SMSRepository) CreateInboundMessage(ctx context.Context, message *models.InboundSMSWebhookPayload) error {
	query := `
		INSERT INTO sms_inbound_messages (
			external_id, from_number, to_number, message_body, provider, received_at
		) VALUES (
			$1, $2, $3, $4, $5, $6
		)
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		message.ID,
		message.From,
		message.To,
		message.Message,
		"sinch",
		message.Timestamp,
	)

	if err != nil {
		return fmt.Errorf("failed to create inbound message: %w", err)
	}

	return nil
}

// GetSMSByExternalID retrieves an SMS message by its external ID
func (r *SMSRepository) GetSMSByExternalID(ctx context.Context, externalID string) (*models.SMS, error) {
	query := `
		SELECT 
			external_id as id, 
			to_number as "to", 
			from_number as "from", 
			message_body as message, 
			status, 
			created_at, 
			updated_at, 
			delivered_at, 
			failed_at, 
			error_message
		FROM sms_messages 
		WHERE external_id = $1
	`

	var sms models.SMS
	err := r.db.QueryRowContext(ctx, query, externalID).Scan(
		&sms.ID,
		&sms.To,
		&sms.From,
		&sms.Message,
		&sms.Status,
		&sms.CreatedAt,
		&sms.UpdatedAt,
		&sms.DeliveredAt,
		&sms.FailedAt,
		&sms.ErrorMessage,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get SMS message: %w", err)
	}

	return &sms, nil
}

// GetSMSHistory retrieves SMS message history with pagination and filtering
func (r *SMSRepository) GetSMSHistory(ctx context.Context, req *models.SMSHistoryRequest) (*models.SMSHistoryResponse, error) {
	// Build the query with filters
	baseQuery := `
		SELECT 
			external_id as id, 
			to_number as "to", 
			from_number as "from", 
			message_body as message, 
			status, 
			created_at, 
			updated_at, 
			delivered_at, 
			failed_at, 
			error_message
		FROM sms_messages 
		WHERE 1=1
	`
	countQuery := `SELECT COUNT(*) FROM sms_messages WHERE 1=1`

	var params []interface{}
	paramIndex := 1

	// Add filters
	if req.From != nil {
		baseQuery += fmt.Sprintf(" AND created_at >= $%d", paramIndex)
		countQuery += fmt.Sprintf(" AND created_at >= $%d", paramIndex)
		params = append(params, req.From)
		paramIndex++
	}

	if req.To != nil {
		baseQuery += fmt.Sprintf(" AND created_at <= $%d", paramIndex)
		countQuery += fmt.Sprintf(" AND created_at <= $%d", paramIndex)
		params = append(params, req.To)
		paramIndex++
	}

	if req.Status != nil {
		baseQuery += fmt.Sprintf(" AND status = $%d", paramIndex)
		countQuery += fmt.Sprintf(" AND status = $%d", paramIndex)
		params = append(params, *req.Status)
		paramIndex++
	}

	if req.Sender != nil {
		baseQuery += fmt.Sprintf(" AND from_number = $%d", paramIndex)
		countQuery += fmt.Sprintf(" AND from_number = $%d", paramIndex)
		params = append(params, *req.Sender)
		paramIndex++
	}

	if req.Recipient != nil {
		baseQuery += fmt.Sprintf(" AND to_number = $%d", paramIndex)
		countQuery += fmt.Sprintf(" AND to_number = $%d", paramIndex)
		params = append(params, *req.Recipient)
		paramIndex++
	}

	// Add pagination
	baseQuery += " ORDER BY created_at DESC"
	baseQuery += fmt.Sprintf(" LIMIT $%d OFFSET $%d", paramIndex, paramIndex+1)
	params = append(params, req.PageSize, (req.Page-1)*req.PageSize)

	// Get total count
	var totalCount int
	err := r.db.QueryRowContext(ctx, countQuery, params[:paramIndex-1]...).Scan(&totalCount)
	if err != nil {
		return nil, fmt.Errorf("failed to get SMS count: %w", err)
	}

	// Get messages
	rows, err := r.db.QueryContext(ctx, baseQuery, params...)
	if err != nil {
		return nil, fmt.Errorf("failed to get SMS history: %w", err)
	}
	defer rows.Close()

	var messages []models.SMSStatusResponse
	for rows.Next() {
		var sms models.SMS
		err := rows.Scan(
			&sms.ID,
			&sms.To,
			&sms.From,
			&sms.Message,
			&sms.Status,
			&sms.CreatedAt,
			&sms.UpdatedAt,
			&sms.DeliveredAt,
			&sms.FailedAt,
			&sms.ErrorMessage,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan SMS row: %w", err)
		}

		messages = append(messages, models.SMSStatusResponse{
			ID:           sms.ID,
			Status:       sms.Status,
			To:           sms.To,
			From:         sms.From,
			CreatedAt:    sms.CreatedAt,
			UpdatedAt:    sms.UpdatedAt,
			DeliveredAt:  sms.DeliveredAt,
			FailedAt:     sms.FailedAt,
			ErrorMessage: sms.ErrorMessage,
		})
	}

	// Calculate total pages
	totalPages := totalCount / req.PageSize
	if totalCount%req.PageSize > 0 {
		totalPages++
	}

	return &models.SMSHistoryResponse{
		Messages:   messages,
		TotalCount: totalCount,
		Page:       req.Page,
		PageSize:   req.PageSize,
		TotalPages: totalPages,
	}, nil
}
