package defender

const BaseURL = "https://graph.microsoft.com/beta/roleManagement/defender"

// RoleDefinition represents a Defender XDR Unified RBAC role definition.
type RoleDefinition struct {
	ID              string           `json:"id,omitempty"`
	DisplayName     string           `json:"displayName"`
	Description     string           `json:"description,omitempty"`
	IsBuiltIn       bool             `json:"isBuiltIn,omitempty"`
	RolePermissions []RolePermission `json:"rolePermissions"`
}

// RolePermission holds the allowed resource actions for a role.
type RolePermission struct {
	AllowedResourceActions []string `json:"allowedResourceActions"`
}

// Entry pairs a parsed role definition with the file it was loaded from.
type Entry struct {
	Role       RoleDefinition
	SourceFile string
}

// graphListResponse is the paged response envelope from the Graph API.
type graphListResponse struct {
	Value    []RoleDefinition `json:"value"`
	NextLink string           `json:"@odata.nextLink,omitempty"`
}
