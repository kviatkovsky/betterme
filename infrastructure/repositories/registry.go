package repositories

import (
	"profile-service/domain/entities"
	"profile-service/infrastructure/priority"
)

type SourceRegistry struct {
	resolver *priority.Resolver
	sources  []entities.ProfileSource
}

func NewSourceRegistry() *SourceRegistry {
	return &SourceRegistry{
		resolver: priority.NewResolver(),
		sources:  make([]entities.ProfileSource, 0),
	}
}

func (r *SourceRegistry) Register(source entities.ProfileSource) {
	r.sources = append(r.sources, source)
}

func (r *SourceRegistry) GetAll() []entities.ProfileSource {
	return r.sources
}

var GlobalRegistry = NewSourceRegistry()

func init() {
	GlobalRegistry.Register(NewSource1(GlobalRegistry.resolver))
	GlobalRegistry.Register(NewSource2(GlobalRegistry.resolver))
	GlobalRegistry.Register(NewSource3(GlobalRegistry.resolver))
	GlobalRegistry.Register(NewSource4(GlobalRegistry.resolver))
}
