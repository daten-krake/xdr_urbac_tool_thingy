package state

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// RoleState tracks a single deployed role.
type RoleState struct {
	ID         string `json:"id"`
	Hash       string `json:"hash"`
	SourceFile string `json:"source_file"`
	DeployedAt string `json:"deployed_at"`
}

// State holds the full deployment state, keyed by role displayName.
type State struct {
	Version int                   `json:"version"`
	Roles   map[string]*RoleState `json:"roles"`
}

// New returns an empty state.
func New() *State {
	return &State{
		Version: 1,
		Roles:   make(map[string]*RoleState),
	}
}

// Load reads the state file from disk. Returns an empty state if the file does not exist.
func Load(path string) (*State, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return New(), nil
		}
		return nil, fmt.Errorf("failed to read state file: %w", err)
	}

	var s State
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("failed to parse state file: %w", err)
	}

	if s.Roles == nil {
		s.Roles = make(map[string]*RoleState)
	}

	return &s, nil
}

// Save writes the state to disk.
func (s *State) Save(path string) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal state: %w", err)
	}
	data = append(data, '\n')

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write state file: %w", err)
	}
	return nil
}

// Set records a deployed role in state.
func (s *State) Set(displayName, id, hash, sourceFile string) {
	s.Roles[displayName] = &RoleState{
		ID:         id,
		Hash:       hash,
		SourceFile: sourceFile,
		DeployedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

// Remove deletes a role from state.
func (s *State) Remove(displayName string) {
	delete(s.Roles, displayName)
}

// Get returns the state for a role, or nil if not tracked.
func (s *State) Get(displayName string) *RoleState {
	return s.Roles[displayName]
}

// Orphaned returns role names that are in the state but not in the given set of
// currently desired displayNames.
func (s *State) Orphaned(desired map[string]bool) []string {
	var orphans []string
	for name := range s.Roles {
		if !desired[name] {
			orphans = append(orphans, name)
		}
	}
	return orphans
}
