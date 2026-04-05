package conferencemock

import (
	"context"

	"github.com/google/uuid"
)

type Provider struct {
	Err error
}

func (p *Provider) CreateConferenceLink(_ context.Context, bookingID uuid.UUID) (string, error) {
	if p.Err != nil {
		return "", p.Err
	}
	return "https://meet.example.com/" + bookingID.String(), nil
}
