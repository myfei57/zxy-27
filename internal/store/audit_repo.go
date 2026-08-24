package store

import (
	"context"
	"encoding/json"

	"elevator/internal/audit"
)

// AuditRepo persists audit events as append-only files.
type AuditRepo struct {
	db *FileStore
}

// AppendAudit appends one durable audit event line.
func (r *AuditRepo) AppendAudit(ctx context.Context, event audit.Event) error {
	return r.db.Append("audits", event)
}

// Audits lists every audit event in append order.
func (r *AuditRepo) Audits(ctx context.Context) ([]audit.Event, error) {
	lines, err := r.db.ReadLines("audits")
	if err != nil {
		return nil, err
	}
	events := make([]audit.Event, 0, len(lines))
	for _, line := range lines {
		var event audit.Event
		if err := json.Unmarshal(line, &event); err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, nil
}
