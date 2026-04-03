package repositories

import (
	"context"
	"profile-service/infrastructure/priority"
)

type Source4 struct {
	resolver *priority.Resolver
}

func NewSource4(resolver *priority.Resolver) *Source4 {
	return &Source4{resolver: resolver}
}

func (s *Source4) Name() string { return "source4" }

func (s *Source4) Priority(field string) int {
	return s.resolver.Priority(s.Name(), field)
}

func (s *Source4) FetchProfile(ctx context.Context, id string) (map[string]interface{}, error) {
	return map[string]interface{}{
		"unknown": "alien",
	}, nil
}
