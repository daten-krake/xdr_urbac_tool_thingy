package defender

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"defender_urbac/internal/graph"
	"defender_urbac/internal/output"
)

// exportRole is the clean structure written to disk (no id/isBuiltIn metadata).
type exportRole struct {
	DisplayName     string           `json:"displayName"`
	Description     string           `json:"description,omitempty"`
	RolePermissions []RolePermission `json:"rolePermissions"`
}

// ExportRoles fetches all role definitions from the tenant and writes each one
// as an individual JSON file in exportDir.
func ExportRoles(c *graph.Client, exportDir string) {
	output.Info("Fetching role definitions from tenant...")
	fmt.Println()

	roles, err := ListRoleDefinitions(c)
	if err != nil {
		output.Error(fmt.Sprintf("Failed to list role definitions: %v", err))
		os.Exit(1)
	}

	if len(roles) == 0 {
		output.Warn("No role definitions found in the tenant.")
		return
	}

	if err := os.MkdirAll(exportDir, 0755); err != nil {
		output.Error(fmt.Sprintf("Failed to create export directory: %v", err))
		os.Exit(1)
	}

	output.Success(fmt.Sprintf("Exporting %d role(s) to %s:", len(roles), exportDir))
	fmt.Println()

	for _, role := range roles {
		tag := "(custom)"
		if role.IsBuiltIn {
			tag = "(built-in)"
		}

		clean := exportRole{
			DisplayName:     role.DisplayName,
			Description:     role.Description,
			RolePermissions: role.RolePermissions,
		}

		data, err := json.MarshalIndent(clean, "", "  ")
		if err != nil {
			output.Error(fmt.Sprintf("  Failed to marshal '%s': %v", role.DisplayName, err))
			continue
		}
		data = append(data, '\n')

		filename := sanitizeFilename(role.DisplayName)
		path := filepath.Join(exportDir, filename)

		if err := os.WriteFile(path, data, 0644); err != nil {
			output.Error(fmt.Sprintf("  Failed to write '%s': %v", path, err))
			continue
		}

		output.Success(fmt.Sprintf("  %s → %s %s", role.DisplayName, filename, tag))
	}

	fmt.Println()
	output.Info(fmt.Sprintf("Exported %d role(s). Review and copy the files you want to manage into your roles/ directory.", len(roles)))
}

var nonAlphaNum = regexp.MustCompile(`[^a-z0-9]+`)

func sanitizeFilename(name string) string {
	name = strings.ToLower(name)
	name = nonAlphaNum.ReplaceAllString(name, "_")
	name = strings.Trim(name, "_")
	return name + ".json"
}
