package repositories

import (
	"context"
	"profile-service/infrastructure/priority"
)

type Source3 struct {
	resolver *priority.Resolver
}

func NewSource3(resolver *priority.Resolver) *Source3 {
	return &Source3{resolver: resolver}
}

func (s *Source3) Name() string { return "source3" }

func (s *Source3) Priority(field string) int {
	return s.resolver.Priority(s.Name(), field)
}

func (s *Source3) FetchProfile(ctx context.Context, id string) (map[string]interface{}, error) {
	return map[string]interface{}{
		"name":       "John Bar",
		"avatar_url": "https://i.pravatar.cc/300",
	}, nil
}
