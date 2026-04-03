package repositories

import (
	"context"
	"profile-service/infrastructure/priority"
)

type Source1 struct {
	resolver *priority.Resolver
}

func NewSource1(resolver *priority.Resolver) *Source1 {
	return &Source1{resolver: resolver}
}

func (s *Source1) Name() string { return "source1" }

func (s *Source1) Priority(field string) int {
	return s.resolver.Priority(s.Name(), field)
}

func (s *Source1) FetchProfile(ctx context.Context, id string) (map[string]interface{}, error) {
	return map[string]interface{}{
		"email": "test@test.com",
		"name":  "Bar Dor",
	}, nil
}
