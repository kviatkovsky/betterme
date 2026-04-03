package repositories

import (
	"context"
	"profile-service/infrastructure/priority"
)

type Source2 struct {
	resolver *priority.Resolver
}

func NewSource2(resolver *priority.Resolver) *Source2 {
	return &Source2{resolver: resolver}
}

func (s *Source2) Name() string { return "source2" }

func (s *Source2) Priority(field string) int {
	return s.resolver.Priority(s.Name(), field)
}

func (s *Source2) FetchProfile(ctx context.Context, id string) (map[string]interface{}, error) {
	return map[string]interface{}{
		"name": "John Foo",
	}, nil
}
