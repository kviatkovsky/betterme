package usecases

import (
	"context"
	"profile-service/domain/entities"
	"testing"
)

type mockSource struct {
	name       string
	priorities map[string]int
	data       map[string]interface{}
}

func (m *mockSource) Name() string { return m.name }

func (m *mockSource) Priority(field string) int {
	if p, ok := m.priorities[field]; ok {
		return p
	}
	return 0
}

func (m *mockSource) FetchProfile(ctx context.Context, id string) (map[string]interface{}, error) {
	return m.data, nil
}

func TestGetProfileUseCase_Execute(t *testing.T) {
	sources := []entities.ProfileSource{
		&mockSource{
			name: "source1",
			priorities: map[string]int{
				"email": 0, "name": 2,
			},
			data: map[string]interface{}{
				"email": "test@test.com",
				"name":  "Bar Dor",
			},
		},
		&mockSource{
			name: "source2",
			priorities: map[string]int{
				"name": 0,
			},
			data: map[string]interface{}{
				"name": "John Foo",
			},
		},
		&mockSource{
			name: "source3",
			priorities: map[string]int{
				"name": 1, "avatar_url": 0,
			},
			data: map[string]interface{}{
				"name":       "John Bar",
				"avatar_url": "https://i.pravatar.cc/300",
			},
		},
		&mockSource{
			name:       "source4",
			priorities: map[string]int{},
			data: map[string]interface{}{
				"unknown": "alien",
			},
		},
	}

	useCase := NewGetProfileUseCase(sources)

	profile, err := useCase.Execute(context.Background(), "550e8400-e29b-41d4-a716-446655440000")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if profile.Email != "test@test.com" {
		t.Errorf("expected email 'test@test.com', got '%s'", profile.Email)
	}
	if profile.Name != "John Foo" {
		t.Errorf("expected name 'John Foo', got '%s'", profile.Name)
	}
	if profile.AvatarURL != "https://i.pravatar.cc/300" {
		t.Errorf("expected avatar_url 'https://i.pravatar.cc/300', got '%s'", profile.AvatarURL)
	}
	extra := profile.GetExtraFields()
	if extra["unknown"] != "alien" {
		t.Errorf("expected unknown 'alien', got '%v'", extra["unknown"])
	}
}

func TestGetProfileUseCase_InvalidUUID(t *testing.T) {
	sources := []entities.ProfileSource{}
	useCase := NewGetProfileUseCase(sources)

	_, err := useCase.Execute(context.Background(), "invalid-uuid")
	if err != ErrInvalidUUID {
		t.Errorf("expected ErrInvalidUUID, got %v", err)
	}
}
