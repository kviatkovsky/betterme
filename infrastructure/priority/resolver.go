package priority

type Resolver struct {
	priorities map[string]map[string]int
}

func NewResolver() *Resolver {
	return &Resolver{
		priorities: map[string]map[string]int{
			"source1": {
				"email": 0,
				"name":  2,
			},
			"source2": {
				"name": 0,
			},
			"source3": {
				"name":       1,
				"avatar_url": 0,
			},
			"source4": {},
		},
	}
}

func (r *Resolver) Priority(sourceName, field string) int {
	if sourcePriorities, ok := r.priorities[sourceName]; ok {
		if p, ok := sourcePriorities[field]; ok {
			return p
		}
	}
	return -1
}
