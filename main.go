package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/joho/godotenv"

	"defender_urbac/internal/auth"
	"defender_urbac/internal/defender"
	"defender_urbac/internal/output"
	"defender_urbac/internal/roles"
)

func main() {
	// Mode flags
	discover := flag.Bool("discover", false, "List available permissions from existing role definitions")
	export := flag.String("export", "", "Export all deployed roles as JSON files to the given directory")
	delete_ := flag.Bool("delete", false, "Delete orphaned roles (in state but no longer in roles dir)")
	dryRun := flag.Bool("dry-run", false, "Preview changes without deploying")

	// Path flags
	rolesDir := flag.String("roles-dir", "./roles", "Path to directory containing role JSON files")
	roleFile := flag.String("role-file", "", "Path to a single role JSON file")
	stateFile := flag.String("state-file", "./defender-urbac.state.json", "Path to state file for tracking deployments")

	// Auth flags
	interactive := flag.Bool("interactive", false, "Use device code login (requires TENANT_ID and CLIENT_ID)")
	federated := flag.Bool("federated", false, "Use DefaultAzureCredential (OIDC in CI, Azure CLI locally)")
	tenantID := flag.String("tenant-id", "", "Azure tenant ID (overrides TENANT_ID from .env)")
	clientID := flag.String("client-id", "", "Azure client ID (overrides CLIENT_ID from .env)")
	clientSecret := flag.String("client-secret", "", "Azure client secret (overrides CLIENT_SECRET from .env)")
	envFile := flag.String("env-file", ".env", "Path to .env file")
	flag.Parse()

	// Load .env
	if _, err := os.Stat(*envFile); err == nil {
		if err := godotenv.Load(*envFile); err != nil {
			output.Warn(fmt.Sprintf("Warning: failed to load %s: %v", *envFile, err))
		}
	}

	cfg := auth.ResolveConfig(*tenantID, *clientID, *clientSecret)

	client, err := auth.Authenticate(cfg, *interactive, *federated)
	if err != nil {
		output.Error(fmt.Sprintf("Error: %v", err))
		os.Exit(1)
	}

	// Discover mode
	if *discover {
		defender.DiscoverPermissions(client)
		return
	}

	// Export mode
	if *export != "" {
		defender.ExportRoles(client, *export)
		return
	}

	// Deploy mode
	files, err := roles.CollectFiles(*roleFile, *rolesDir)
	if err != nil {
		output.Error(fmt.Sprintf("Error: %v", err))
		os.Exit(1)
	}

	entries, err := roles.ParseAndValidate(files)
	if err != nil {
		output.Error(fmt.Sprintf("Error: %v", err))
		os.Exit(1)
	}

	output.Success(fmt.Sprintf("All %d role file(s) validated successfully.", len(entries)))
	fmt.Println()

	defender.Deploy(client, entries, defender.DeployOpts{
		DryRun:    *dryRun,
		Delete:    *delete_,
		StatePath: *stateFile,
	})
}
