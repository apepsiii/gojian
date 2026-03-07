package audit

import (
	"context"
	"encoding/json"
)

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) Log(ctx context.Context, entry Entry, payload interface{}) error {
	if s == nil || s.repository == nil {
		return nil
	}
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		entry.Payload = string(encoded)
	}
	return s.repository.Create(ctx, entry)
}

// List retrieves audit log entries using the given filter. Limit defaults to 50,
// max 200. Entries are returned newest-first.
func (s *Service) List(ctx context.Context, filter ListFilter) ([]Entry, error) {
	if s == nil || s.repository == nil {
		return []Entry{}, nil
	}
	return s.repository.List(ctx, filter)
}