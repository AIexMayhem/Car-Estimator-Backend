package mocks

import (
	"context"
	"github.com/nikita-itmo-gh-acc/car_estimator_authorization/domain"
	"time"
)

func (m *ISessionSaver) Rotate(ctx context.Context, token string, s *domain.Session, ttl time.Duration) (string, error) {
	r := m.Called(ctx, token, s, ttl)
	return r.String(0), r.Error(1)
}
