package defender

import (
	"encoding/json"
	"fmt"
	"net/url"

	"defender_urbac/internal/graph"
)

// ListRoleDefinitions returns all role definitions (built-in and custom) from the tenant,
// handling paged responses automatically.
func ListRoleDefinitions(c *graph.Client) ([]RoleDefinition, error) {
	uri := BaseURL + "/roleDefinitions"
	var all []RoleDefinition

	for uri != "" {
		data, err := c.Get(uri)
		if err != nil {
			return nil, err
		}

		var resp graphListResponse
		if err := json.Unmarshal(data, &resp); err != nil {
			return nil, fmt.Errorf("failed to parse response: %w", err)
		}

		all = append(all, resp.Value...)
		uri = resp.NextLink
	}

	return all, nil
}

// FindExistingRole looks up a role definition by displayName, using a server-side
// $filter when supported and falling back to client-side filtering.
func FindExistingRole(c *graph.Client, displayName string) (*RoleDefinition, error) {
	encoded := url.QueryEscape(displayName)
	uri := fmt.Sprintf("%s/roleDefinitions?$filter=displayName eq '%s'", BaseURL, encoded)

	data, err := c.Get(uri)
	if err != nil {
		// $filter may not be supported; fall back to client-side filtering
		all, err2 := ListRoleDefinitions(c)
		if err2 != nil {
			return nil, err2
		}
		for i := range all {
			if all[i].DisplayName == displayName {
				return &all[i], nil
			}
		}
		return nil, nil
	}

	var resp graphListResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}

	if len(resp.Value) > 0 {
		return &resp.Value[0], nil
	}
	return nil, nil
}
