package defender

import (
	"encoding/json"
	"fmt"
	"os"

	"defender_urbac/internal/graph"
	"defender_urbac/internal/output"
	"defender_urbac/internal/state"
)

// DeployOpts controls deployment behavior.
type DeployOpts struct {
	DryRun    bool
	Delete    bool
	StatePath string
}

// Deploy creates/updates roles, skips unchanged ones (via hash), and optionally
// deletes orphaned roles that are tracked in state but no longer have a source file.
func Deploy(c *graph.Client, roles []Entry, opts DeployOpts) {
	st, err := state.Load(opts.StatePath)
	if err != nil {
		output.Error(fmt.Sprintf("Error loading state: %v", err))
		os.Exit(1)
	}

	output.Success(fmt.Sprintf("Found %d role file(s) to deploy:", len(roles)))
	for _, r := range roles {
		fmt.Printf("  - %s\n", r.SourceFile)
	}
	fmt.Println()

	// Fetch all portal roles once for drift detection (deleted-in-portal check)
	portalRoles := make(map[string]*RoleDefinition)
	if listed, err := ListRoleDefinitions(c); err != nil {
		output.Warn(fmt.Sprintf("Warning: could not fetch portal roles for drift detection: %v", err))
		portalRoles = nil // signal that drift detection is unavailable
	} else {
		for i := range listed {
			portalRoles[listed[i].DisplayName] = &listed[i]
		}
	}

	var successCount, skipCount, failCount, recreateCount int

	desiredNames := make(map[string]bool)

	for _, entry := range roles {
		desiredNames[entry.Role.DisplayName] = true
		result := deployRole(c, entry, st, opts.DryRun, portalRoles)
		switch result {
		case resultSuccess:
			successCount++
		case resultSkipped:
			skipCount++
		case resultFailed:
			failCount++
		case resultRecreated:
			recreateCount++
		}
		fmt.Println()
	}

	// Delete orphaned roles
	var deleteCount int
	if opts.Delete {
		deleteCount = deleteOrphaned(c, st, desiredNames, opts.DryRun)
	}

	// Save state
	if !opts.DryRun {
		if err := st.Save(opts.StatePath); err != nil {
			output.Error(fmt.Sprintf("Error saving state: %v", err))
		}
	}

	// Summary
	output.Success("=========== Deployment Summary ===========")
	fmt.Printf("  Total:     %d\n", len(roles))
	output.Success(fmt.Sprintf("  Succeeded: %d", successCount))
	if recreateCount > 0 {
		output.Warn(fmt.Sprintf("  Recreated: %d (deleted from portal)", recreateCount))
	}
	if skipCount > 0 {
		output.Info(fmt.Sprintf("  Unchanged: %d", skipCount))
	}
	if deleteCount > 0 {
		output.Warn(fmt.Sprintf("  Deleted:   %d", deleteCount))
	}
	if failCount > 0 {
		output.Error(fmt.Sprintf("  Failed:    %d", failCount))
	}
	output.Success("===========================================")

	if failCount > 0 {
		os.Exit(1)
	}
}

type deployResult int

const (
	resultSuccess   deployResult = iota
	resultSkipped
	resultFailed
	resultRecreated
)

func deployRole(c *graph.Client, entry Entry, st *state.State, dryRun bool, portalRoles map[string]*RoleDefinition) deployResult {
	role := entry.Role
	hash := HashRole(role)
	output.Info(fmt.Sprintf("Processing role: %s", role.DisplayName))
	output.Gray(fmt.Sprintf("  Source: %s", entry.SourceFile))
	output.Gray(fmt.Sprintf("  Hash:   %s", hash[:16]))

	driftDetected := false

	// Check state for unchanged roles
	if prev := st.Get(role.DisplayName); prev != nil && prev.Hash == hash {
		if portalRoles != nil {
			if _, exists := portalRoles[role.DisplayName]; exists {
				output.Success("  Unchanged (skipping).")
				return resultSkipped
			}
			// Role was deleted from the portal but still in state — recreate it
			output.Warn("  Role was deleted from portal. Recreating...")
			driftDetected = true
		} else {
			// Could not fetch portal roles; assume unchanged
			output.Success("  Unchanged (skipping).")
			return resultSkipped
		}
	}

	permCount := 0
	for _, p := range role.RolePermissions {
		permCount += len(p.AllowedResourceActions)
	}

	existing, err := FindExistingRole(c, role.DisplayName)
	if err != nil {
		output.Error(fmt.Sprintf("  Failed to check existing role: %v", err))
		return resultFailed
	}

	if existing != nil {
		if !updateRole(c, existing, role, permCount, dryRun) {
			return resultFailed
		}
		if !dryRun {
			st.Set(role.DisplayName, existing.ID, hash, entry.SourceFile)
		}
		if driftDetected {
			return resultRecreated
		}
		return resultSuccess
	}

	id := createRole(c, role, permCount, dryRun)
	if id == "" && !dryRun {
		return resultFailed
	}
	if !dryRun {
		st.Set(role.DisplayName, id, hash, entry.SourceFile)
	}
	if driftDetected {
		return resultRecreated
	}
	return resultSuccess
}

func updateRole(c *graph.Client, existing *RoleDefinition, role RoleDefinition, permCount int, dryRun bool) bool {
	output.Warn(fmt.Sprintf("  Role already exists (id: %s). Updating...", existing.ID))

	if dryRun {
		output.Warn(fmt.Sprintf("  [dry-run] Would update role '%s' with %d permission(s)", role.DisplayName, permCount))
		return true
	}

	body := map[string]interface{}{
		"description":     role.Description,
		"rolePermissions": role.RolePermissions,
	}

	uri := fmt.Sprintf("%s/roleDefinitions/%s", BaseURL, existing.ID)
	if err := c.Patch(uri, body); err != nil {
		output.Error(fmt.Sprintf("  Failed to update: %v", err))
		return false
	}

	output.Success("  Updated successfully.")
	return true
}

// createRole returns the new role ID on success, or empty string on failure.
func createRole(c *graph.Client, role RoleDefinition, permCount int, dryRun bool) string {
	output.Warn("  Role does not exist. Creating...")

	if dryRun {
		output.Warn(fmt.Sprintf("  [dry-run] Would create role '%s' with %d permission(s)", role.DisplayName, permCount))
		return "dry-run"
	}

	body := map[string]interface{}{
		"displayName":     role.DisplayName,
		"description":     role.Description,
		"rolePermissions": role.RolePermissions,
	}

	uri := BaseURL + "/roleDefinitions"
	respData, err := c.Post(uri, body)
	if err != nil {
		output.Error(fmt.Sprintf("  Failed to create: %v", err))
		return ""
	}

	var created RoleDefinition
	if err := json.Unmarshal(respData, &created); err == nil && created.ID != "" {
		output.Success(fmt.Sprintf("  Created successfully (id: %s).", created.ID))
		return created.ID
	}

	output.Success("  Created successfully.")
	return "unknown"
}

func deleteOrphaned(c *graph.Client, st *state.State, desired map[string]bool, dryRun bool) int {
	orphans := st.Orphaned(desired)
	if len(orphans) == 0 {
		return 0
	}

	fmt.Println()
	output.Warn(fmt.Sprintf("Found %d orphaned role(s) to delete:", len(orphans)))

	deleted := 0
	for _, name := range orphans {
		rs := st.Get(name)
		output.Info(fmt.Sprintf("Deleting role: %s (id: %s)", name, rs.ID))

		if dryRun {
			output.Warn(fmt.Sprintf("  [dry-run] Would delete role '%s'", name))
			deleted++
			continue
		}

		uri := fmt.Sprintf("%s/roleDefinitions/%s", BaseURL, rs.ID)
		if err := c.Delete(uri); err != nil {
			output.Error(fmt.Sprintf("  Failed to delete: %v", err))
			continue
		}

		output.Success("  Deleted successfully.")
		st.Remove(name)
		deleted++
	}

	return deleted
}
