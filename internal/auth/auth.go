package auth

import (
	"context"
	"fmt"
	"os"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"

	"defender_urbac/internal/graph"
	"defender_urbac/internal/output"
)

// Config holds the credentials needed to authenticate against Microsoft Graph.
type Config struct {
	TenantID     string
	ClientID     string
	ClientSecret string
}

// ResolveConfig builds a Config from environment variables, with CLI flag overrides.
func ResolveConfig(flagTenant, flagClient, flagSecret string) Config {
	cfg := Config{
		TenantID:     os.Getenv("TENANT_ID"),
		ClientID:     os.Getenv("CLIENT_ID"),
		ClientSecret: os.Getenv("CLIENT_SECRET"),
	}

	if flagTenant != "" {
		cfg.TenantID = flagTenant
	}
	if flagClient != "" {
		cfg.ClientID = flagClient
	}
	if flagSecret != "" {
		cfg.ClientSecret = flagSecret
	}

	return cfg
}

// Authenticate creates a Graph client using the selected auth method:
//   - federated:   DefaultAzureCredential (OIDC in CI, Azure CLI locally)
//   - interactive: device-code flow
//   - default:     client secret from .env / flags
func Authenticate(cfg Config, interactive, federated bool) (*graph.Client, error) {
	if federated {
		return authenticateFederated(cfg)
	}
	if interactive {
		return authenticateDeviceCode(cfg)
	}
	return authenticateClientSecret(cfg)
}

func authenticateFederated(cfg Config) (*graph.Client, error) {
	scopes := []string{"https://graph.microsoft.com/.default"}

	output.Info("Authenticating via default Azure credential chain (OIDC / Azure CLI)...")
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create credential: %w", err)
	}

	if _, err := cred.GetToken(context.Background(), policy.TokenRequestOptions{Scopes: scopes}); err != nil {
		return nil, fmt.Errorf("authentication failed: %w", err)
	}

	tenant := cfg.TenantID
	if tenant == "" {
		tenant = "(auto-detected)"
	}
	output.Success(fmt.Sprintf("  Authenticated to tenant: %s", tenant))
	fmt.Println()

	return graph.NewClient(cred, scopes), nil
}

func authenticateDeviceCode(cfg Config) (*graph.Client, error) {
	if cfg.TenantID == "" || cfg.ClientID == "" {
		return nil, fmt.Errorf("TENANT_ID and CLIENT_ID are required for interactive login")
	}

	scopes := []string{"https://graph.microsoft.com/RoleManagement.ReadWrite.Defender"}

	output.Info("Authenticating via device code flow...")
	cred, err := azidentity.NewDeviceCodeCredential(&azidentity.DeviceCodeCredentialOptions{
		TenantID: cfg.TenantID,
		ClientID: cfg.ClientID,
		UserPrompt: func(_ context.Context, msg azidentity.DeviceCodeMessage) error {
			fmt.Println(msg.Message)
			return nil
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create credential: %w", err)
	}

	if _, err := cred.GetToken(context.Background(), policy.TokenRequestOptions{Scopes: scopes}); err != nil {
		return nil, fmt.Errorf("authentication failed: %w", err)
	}

	output.Success(fmt.Sprintf("  Authenticated to tenant: %s", cfg.TenantID))
	fmt.Println()

	return graph.NewClient(cred, scopes), nil
}

func authenticateClientSecret(cfg Config) (*graph.Client, error) {
	if cfg.TenantID == "" || cfg.ClientID == "" || cfg.ClientSecret == "" {
		return nil, fmt.Errorf("TENANT_ID, CLIENT_ID, and CLIENT_SECRET are required (set in .env or via flags)")
	}

	scopes := []string{"https://graph.microsoft.com/.default"}

	output.Info("Authenticating via client credentials...")
	cred, err := azidentity.NewClientSecretCredential(cfg.TenantID, cfg.ClientID, cfg.ClientSecret, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create credential: %w", err)
	}

	if _, err := cred.GetToken(context.Background(), policy.TokenRequestOptions{Scopes: scopes}); err != nil {
		return nil, fmt.Errorf("authentication failed: %w", err)
	}

	output.Success(fmt.Sprintf("  Authenticated to tenant: %s", cfg.TenantID))
	fmt.Println()

	return graph.NewClient(cred, scopes), nil
}
