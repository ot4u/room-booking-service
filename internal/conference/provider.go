package conference

import (
	"context"

	"github.com/google/uuid"
)

type Provider interface {
	CreateConferenceLink(ctx context.Context, bookingID uuid.UUID) (string, error)
}
