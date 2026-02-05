package defender

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

// hashPayload is the canonical representation used for hashing. Only fields that
// affect the deployed role are included (no id, isBuiltIn, etc).
type hashPayload struct {
	DisplayName     string           `json:"displayName"`
	Description     string           `json:"description"`
	RolePermissions []RolePermission `json:"rolePermissions"`
}

// HashRole returns a deterministic SHA-256 hex digest of the role definition.
// Two roles with identical displayName, description, and permissions produce the
// same hash regardless of JSON formatting or field ordering in the source file.
func HashRole(role RoleDefinition) string {
	payload := hashPayload{
		DisplayName:     role.DisplayName,
		Description:     role.Description,
		RolePermissions: role.RolePermissions,
	}
	data, _ := json.Marshal(payload)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
