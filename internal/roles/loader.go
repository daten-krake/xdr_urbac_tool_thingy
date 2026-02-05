package roles

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"defender_urbac/internal/defender"
)

// CollectFiles returns the JSON file paths to process, either a single file or
// all *.json files in a directory (sorted alphabetically).
func CollectFiles(roleFile, rolesDir string) ([]string, error) {
	if roleFile != "" {
		if _, err := os.Stat(roleFile); err != nil {
			return nil, fmt.Errorf("role file not found: %s", roleFile)
		}
		return []string{roleFile}, nil
	}

	if _, err := os.Stat(rolesDir); err != nil {
		return nil, fmt.Errorf("roles directory not found: %s", rolesDir)
	}

	entries, err := os.ReadDir(rolesDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read directory %s: %w", rolesDir, err)
	}

	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".json") {
			files = append(files, filepath.Join(rolesDir, e.Name()))
		}
	}

	if len(files) == 0 {
		return nil, fmt.Errorf("no .json files found in %s", rolesDir)
	}

	sort.Strings(files)
	return files, nil
}

// ParseAndValidate reads each file, unmarshals the role definition, and validates
// that all required fields are present. Returns the validated entries.
func ParseAndValidate(files []string) ([]defender.Entry, error) {
	var entries []defender.Entry

	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			return nil, fmt.Errorf("failed to read %s: %w", f, err)
		}

		var role defender.RoleDefinition
		if err := json.Unmarshal(data, &role); err != nil {
			return nil, fmt.Errorf("invalid JSON in %s: %w", filepath.Base(f), err)
		}

		if err := validate(role, filepath.Base(f)); err != nil {
			return nil, err
		}

		entries = append(entries, defender.Entry{Role: role, SourceFile: filepath.Base(f)})
	}

	return entries, nil
}

func validate(role defender.RoleDefinition, file string) error {
	if role.DisplayName == "" {
		return fmt.Errorf("role in %s is missing 'displayName'", file)
	}
	if len(role.RolePermissions) == 0 {
		return fmt.Errorf("role '%s' in %s has no 'rolePermissions'", role.DisplayName, file)
	}
	for _, perm := range role.RolePermissions {
		if len(perm.AllowedResourceActions) == 0 {
			return fmt.Errorf("role '%s' in %s has empty 'allowedResourceActions'", role.DisplayName, file)
		}
	}
	return nil
}
