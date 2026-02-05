package defender

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"defender_urbac/internal/graph"
	"defender_urbac/internal/output"
)

// DiscoverPermissions queries all existing role definitions in the tenant and
// prints every unique allowedResourceAction, grouped by category.
func DiscoverPermissions(c *graph.Client) {
	output.Info("Discovering available permissions from existing role definitions...")
	fmt.Println()

	roles, err := ListRoleDefinitions(c)
	if err != nil {
		output.Error(fmt.Sprintf("Failed to list role definitions: %v", err))
		os.Exit(1)
	}

	if len(roles) == 0 {
		output.Warn("No role definitions found in the tenant.")
		output.Warn("The tenant may not have Unified RBAC activated.")
		return
	}

	output.Success(fmt.Sprintf("Found %d role definition(s):", len(roles)))
	fmt.Println()

	for _, role := range roles {
		tag := "(custom)"
		if role.IsBuiltIn {
			tag = "(built-in)"
		}
		fmt.Printf("  [%s] %s %s\n", role.ID, role.DisplayName, tag)
	}
	fmt.Println()

	actions := extractUniqueActions(roles)

	output.Success(fmt.Sprintf("Available allowedResourceActions (%d unique):", len(actions)))
	fmt.Println()

	printGrouped(actions)

	output.Info("Copy these values into your role JSON files under allowedResourceActions.")
}

func extractUniqueActions(roles []RoleDefinition) []string {
	set := make(map[string]bool)
	for _, role := range roles {
		for _, perm := range role.RolePermissions {
			for _, action := range perm.AllowedResourceActions {
				set[action] = true
			}
		}
	}

	actions := make([]string, 0, len(set))
	for a := range set {
		actions = append(actions, a)
	}
	sort.Strings(actions)
	return actions
}

func printGrouped(actions []string) {
	groups := make(map[string][]string)
	for _, a := range actions {
		parts := strings.Split(a, "/")
		category := "other"
		if len(parts) >= 2 {
			category = parts[1]
		}
		groups[category] = append(groups[category], a)
	}

	keys := make([]string, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, cat := range keys {
		output.Warn(fmt.Sprintf("  -- %s --", cat))
		for _, action := range groups[cat] {
			fmt.Printf("    %s\n", action)
		}
		fmt.Println()
	}
}
