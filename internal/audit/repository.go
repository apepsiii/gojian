package audit

import (
	"context"
	"database/sql"
	"strings"

	"cbt_apep/internal/db"
	"cbt_apep/internal/repository"
)

// ListFilter holds optional filter parameters for listing audit log entries.
type ListFilter struct {
	ActorID    *int64
	EventName  string
	EntityType string
	Limit      int
	Offset     int
}

type Repository interface {
	Create(ctx context.Context, entry Entry) error
	List(ctx context.Context, filter ListFilter) ([]Entry, error)
}

type SQLRepository struct {
	base *repository.Base
}

func NewRepository(client *db.Client) *SQLRepository {
	return &SQLRepository{base: repository.NewBase(client)}
}

func (r *SQLRepository) Create(ctx context.Context, entry Entry) error {
	if r.base == nil || !r.base.Enabled() {
		return nil
	}

	const query = `
		INSERT INTO audit_logs (actor_type, actor_id, event_name, entity_type, entity_id, request_id, payload)
		VALUES (?, ?, ?, ?, ?, ?, ?)`

	_, err := r.base.Executor(nil).ExecContext(
		ctx,
		query,
		entry.ActorType,
		nullInt64(entry.ActorID),
		entry.EventName,
		entry.EntityType,
		nullInt64(entry.EntityID),
		nullString(entry.RequestID),
		nullString(entry.Payload),
	)
	return err
}

func (r *SQLRepository) List(ctx context.Context, filter ListFilter) ([]Entry, error) {
	if r.base == nil || !r.base.Enabled() {
		return []Entry{}, nil
	}

	limit := filter.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	var conditions []string
	var args []interface{}

	if filter.ActorID != nil {
		conditions = append(conditions, "actor_id = ?")
		args = append(args, *filter.ActorID)
	}
	if filter.EventName != "" {
		conditions = append(conditions, "event_name = ?")
		args = append(args, filter.EventName)
	}
	if filter.EntityType != "" {
		conditions = append(conditions, "entity_type = ?")
		args = append(args, filter.EntityType)
	}

	query := `SELECT id, actor_type, actor_id, event_name, entity_type, entity_id, request_id, payload, created_at
		FROM audit_logs`
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " ORDER BY id DESC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	rows, err := r.base.Executor(nil).QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []Entry
	for rows.Next() {
		var e Entry
		var actorID sql.NullInt64
		var entityID sql.NullInt64
		var requestID sql.NullString
		var payload sql.NullString

		if err := rows.Scan(
			&e.ID, &e.ActorType, &actorID, &e.EventName,
			&e.EntityType, &entityID, &requestID, &payload, &e.CreatedAt,
		); err != nil {
			return nil, err
		}
		if actorID.Valid {
			e.ActorID = &actorID.Int64
		}
		if entityID.Valid {
			e.EntityID = &entityID.Int64
		}
		e.RequestID = requestID.String
		e.Payload = payload.String
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if entries == nil {
		entries = []Entry{}
	}
	return entries, nil
}

func nullInt64(value *int64) sql.NullInt64 {
	if value == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: *value, Valid: true}
}

func nullString(value string) sql.NullString {
	if value == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: value, Valid: true}
}