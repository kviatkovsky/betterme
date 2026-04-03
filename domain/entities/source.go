package entities

import "context"

type ProfileSource interface {
	Name() string
	Priority(field string) int
	FetchProfile(ctx context.Context, id string) (map[string]interface{}, error)
}
