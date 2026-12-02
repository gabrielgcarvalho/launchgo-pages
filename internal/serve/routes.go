package serve

import (
	"encoding/json"
	"fmt"
	"os"
)

// RouteResolver maps a request host to a deployment ID.
// Phase 4 will replace the static JSON file with a Postgres lookup.
type RouteResolver interface {
	DeployID(host string) (string, bool)
}

// StaticRoutes is an in-memory host→deployID map loaded from JSON.
type StaticRoutes map[string]string

func (r StaticRoutes) DeployID(host string) (string, bool) {
	id, ok := r[host]
	return id, ok
}

// LoadRoutesFile reads a JSON file of host→deployID mappings.
func LoadRoutesFile(path string) (StaticRoutes, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read routes file: %w", err)
	}
	var r StaticRoutes
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("parse routes file: %w", err)
	}
	return r, nil
}
