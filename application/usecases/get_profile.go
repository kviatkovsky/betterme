package usecases

import (
	"context"
	"errors"
	"profile-service/domain/entities"

	"github.com/google/uuid"
)

var ErrInvalidUUID = errors.New("invalid uuid format")

type GetProfileUseCase struct {
	sources []entities.ProfileSource
}

func NewGetProfileUseCase(sources []entities.ProfileSource) *GetProfileUseCase {
	return &GetProfileUseCase{
		sources: sources,
	}
}

func (u *GetProfileUseCase) Execute(ctx context.Context, profileID string) (*entities.Profile, error) {
	if err := uuid.Validate(profileID); err != nil {
		return nil, ErrInvalidUUID
	}

	profile := &entities.Profile{
		ID: profileID,
	}

	knownFields := []string{"email", "name", "avatar_url"}

	sourceData := u.fetchAllSourceData(ctx, profileID)

	for _, field := range knownFields {
		value := u.resolveField(field, sourceData)
		if value != "" {
			u.setProfileField(profile, field, value)
		}
	}

	u.resolveExtraFields(profile, sourceData)

	return profile, nil
}

func (u *GetProfileUseCase) fetchAllSourceData(ctx context.Context, profileID string) map[string]map[string]interface{} {
	sourceData := make(map[string]map[string]interface{})
	for _, source := range u.sources {
		data, err := source.FetchProfile(ctx, profileID)
		if err != nil {
			sourceData[source.Name()] = nil
			continue
		}
		sourceData[source.Name()] = data
	}
	return sourceData
}

func (u *GetProfileUseCase) resolveField(field string, sourceData map[string]map[string]interface{}) string {
	bestPriority := 999
	var bestValue string

	for _, source := range u.sources {
		priority := source.Priority(field)
		if priority < 0 {
			continue
		}

		data := sourceData[source.Name()]
		if data == nil {
			continue
		}

		if val, ok := data[field]; ok {
			if priority < bestPriority {
				bestPriority = priority
				if strVal, ok := val.(string); ok {
					bestValue = strVal
				}
			}
		}
	}

	if bestPriority != 999 {
		return bestValue
	}
	return ""
}

func (u *GetProfileUseCase) setProfileField(profile *entities.Profile, field string, value string) {
	switch field {
	case "email":
		profile.Email = value
	case "name":
		profile.Name = value
	case "avatar_url":
		profile.AvatarURL = value
	}
}

func (u *GetProfileUseCase) resolveExtraFields(profile *entities.Profile, sourceData map[string]map[string]interface{}) {
	extraFields := make(map[string]int)
	extraValues := make(map[string]string)

	knownFields := map[string]bool{
		"email":      true,
		"name":       true,
		"avatar_url": true,
	}

	for _, source := range u.sources {
		data := sourceData[source.Name()]
		if data == nil {
			continue
		}

		for key, val := range data {
			if knownFields[key] {
				continue
			}

			if priority := source.Priority(key); priority >= 0 {
				if strVal, ok := val.(string); ok {
					if currentPriority, exists := extraFields[key]; !exists || priority < currentPriority {
						extraFields[key] = priority
						extraValues[key] = strVal
					}
				}
			}
		}
	}

	for key, val := range extraValues {
		profile.SetExtraField(key, val)
	}
}
