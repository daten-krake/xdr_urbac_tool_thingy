# Defender XDR Unified RBAC Role Deployment

Deploy custom role definitions to Microsoft Defender XDR Unified RBAC from individual JSON files using the Microsoft Graph API.

## THIS IS WORK IN PROGRESS DOCUMENTATION IS AI GENERATED

- TODO: Add function to add Entra Groups to the deployed roles and handel them in the state

## Directory Structure

```
defender_urbac/
├── main.go                        # Entry point
├── internal/                      # Packages
│   ├── auth/auth.go               # Authentication (device code, client secret, federated)
│   ├── defender/                   # Defender XDR API operations
│   │   ├── api.go                 # List / find role definitions
│   │   ├── deploy.go              # Create / update / delete roles
│   │   ├── discover.go            # Permission discovery
│   │   ├── export.go              # Export roles to JSON files
│   │   ├── hash.go                # SHA-256 hashing for state tracking
│   │   └── types.go               # RoleDefinition, RolePermission, Entry
│   ├── graph/client.go            # Generic Graph HTTP client
│   ├── output/output.go           # Colored terminal output
│   ├── roles/loader.go            # JSON file loading and validation
│   └── state/state.go             # Deployment state persistence
├── roles/                         # One JSON file per role
│   ├── reader.json
│   ├── security_analyst.json
│   └── security_engineer.json
├── defender-urbac.state.json      # Tracks deployed roles (auto-generated)
├── .env.example
├── go.mod / go.sum
└── README.md
```

## Prerequisites

- **Microsoft Entra ID P1 or P2** license
- An **App Registration** in Entra ID with:
  - `RoleManagement.ReadWrite.Defender` (Application permission for client credentials, or Delegated permission for interactive)
  - For interactive mode: **"Allow public client flows"** enabled on the app registration
- One of the following Entra roles for the calling identity:
  - Global Administrator
  - Security Administrator
- Defender XDR Unified RBAC must be [activated](https://learn.microsoft.com/en-us/defender-xdr/activate-defender-rbac) in the tenant

## Build

```bash
go build -o defender-urbac .
```

## Configuration

### .env File

Copy the example and fill in your values:

```bash
cp .env.example .env
```

```env
TENANT_ID=00000000-0000-0000-0000-000000000000
CLIENT_ID=00000000-0000-0000-0000-000000000000
CLIENT_SECRET=your-client-secret-here
```

The `.env` file is loaded automatically. Omit `CLIENT_SECRET` if you only use interactive mode.

### CLI Flags

Flags override `.env` values.

| Flag | Default | Description |
|---|---|---|
| `-discover` | `false` | List available permissions from existing role definitions |
| `-export` | | Export all deployed roles as JSON to the given directory |
| `-delete` | `false` | Delete orphaned roles (tracked in state but no longer in roles dir) |
| `-dry-run` | `false` | Preview changes without deploying |
| `-roles-dir` | `./roles` | Path to directory containing role JSON files |
| `-role-file` | | Path to a single role JSON file (overrides `-roles-dir`) |
| `-state-file` | `./defender-urbac.state.json` | Path to state file for tracking deployments |
| `-interactive` | `false` | Use device code login instead of client credentials |
| `-federated` | `false` | Use DefaultAzureCredential (OIDC in CI, Azure CLI locally) |
| `-tenant-id` | | Override `TENANT_ID` from `.env` |
| `-client-id` | | Override `CLIENT_ID` from `.env` |
| `-client-secret` | | Override `CLIENT_SECRET` from `.env` |
| `-env-file` | `.env` | Path to `.env` file |

## Authentication

### Federated / OIDC (recommended for CI)

Uses `DefaultAzureCredential` which auto-detects the environment: OIDC in GitHub Actions, Azure CLI session locally, Managed Identity on Azure VMs.

```bash
./defender-urbac -federated
```

No secrets are stored. The credential chain tries (in order): environment variables, workload identity, managed identity, Azure CLI.

### Client Credentials (for local automation)

Requires `TENANT_ID`, `CLIENT_ID`, and `CLIENT_SECRET` (via `.env` or flags). The app registration needs the **Application** permission `RoleManagement.ReadWrite.Defender` with admin consent.

```bash
./defender-urbac
```

Or with flags:

```bash
./defender-urbac -tenant-id "xxx" -client-id "xxx" -client-secret "xxx"
```

### Device Code Login (for manual use)

Requires `TENANT_ID` and `CLIENT_ID`. The app registration needs the **Delegated** permission `RoleManagement.ReadWrite.Defender` and "Allow public client flows" enabled.

```bash
./defender-urbac -interactive
```

The tool prints a URL and code. Open the URL in a browser, enter the code, and sign in.

## Usage

### 1. Discover Available Permissions (recommended first step)

The `microsoft.xdr/*` resource action strings are not fully documented by Microsoft. Run discovery mode to list all valid permission strings from your tenant's existing built-in roles:

```bash
./defender-urbac -discover -interactive
```

This queries all role definitions and extracts every unique `allowedResourceAction`, grouped by category. Use this output to validate or update your role JSON files.

### 2. Export Existing Roles

Export all currently deployed roles (built-in and custom) from your tenant as individual JSON files:

```bash
./defender-urbac -export ./exported-roles -interactive
```

Each role is written as a clean JSON file (no internal IDs) that you can copy into `roles/` and manage going forward.

### 3. Deploy All Roles

```bash
./defender-urbac -interactive
```

Reads every `*.json` file from `./roles/` (alphabetically) and deploys each one:

- **New role**: created via POST
- **Changed role**: updated via PATCH (detected by SHA-256 hash)
- **Unchanged role**: skipped (hash matches state)

Deployment state is tracked in `defender-urbac.state.json`.

### 4. Deploy with Cleanup

```bash
./defender-urbac -delete -interactive
```

Same as deploy, but also **deletes** roles that are tracked in the state file but no longer have a corresponding JSON file in the roles directory. This gives you a desired-state model: remove a file, re-deploy with `-delete`, and the role is cleaned up.

### 5. Deploy a Single Role

```bash
./defender-urbac -role-file ./roles/reader.json -interactive
```

### 6. Preview Changes (dry run)

```bash
./defender-urbac -dry-run -interactive
```

Shows what would be created, updated, or deleted without making any changes.

## Role JSON Format

Each JSON file defines a single role. The structure maps directly to the [Microsoft Graph `unifiedRoleDefinition`](https://learn.microsoft.com/en-us/graph/api/rbacapplication-post-roledefinitions?view=graph-rest-beta) resource:

```json
{
  "displayName": "My Custom Role",
  "description": "What this role is for.",
  "rolePermissions": [
    {
      "allowedResourceActions": [
        "microsoft.xdr/secops/securitydata/securitydatabasics/read",
        "microsoft.xdr/secops/securitydata/alerts/manage"
      ]
    }
  ]
}
```

| Field | Required | Description |
|---|---|---|
| `displayName` | Yes | Name shown in the Defender portal |
| `description` | No | Human-readable description |
| `rolePermissions` | Yes | Array with at least one entry |
| `rolePermissions[].allowedResourceActions` | Yes | Array of `microsoft.xdr/*` permission strings |

## Included Roles

### Defender - Reader (`reader.json`)

Read-only access for auditors, compliance staff, or stakeholders.

| Permission | Level |
|---|---|
| Security data basics | Read |
| Hunting schema (raw data) | Read |
| Security posture | Read |
| Core security settings | Read |

### Defender - Security Analyst (`security_analyst.json`)

Day-to-day SOC analyst role for triage, investigation, and incident response.

| Permission | Level |
|---|---|
| Security data basics | Read |
| Alerts | Manage |
| Response actions | Manage |
| Basic live response | Manage |
| Hunting schema (raw data) | Read |
| Email metadata (raw data) | Read |
| Security posture | Read |
| Core security settings | Read |

### Defender - Security Engineer (`security_engineer.json`)

Senior engineer / security architect with full operational and configuration access.

| Permission | Level |
|---|---|
| Security data basics | Read |
| Alerts | Manage |
| Response actions | Manage |
| Basic live response | Manage |
| Advanced live response | Manage |
| File collection | Manage |
| Email quarantine | Manage |
| Email advanced actions | Manage |
| Hunting schema (raw data) | Read |
| Email metadata (raw data) | Read |
| Email content (raw data) | Read |
| Security posture | Read + Manage |
| Core security settings | Read + Manage |
| Detection tuning | Manage |

## Important: Validating Permission Strings

The `microsoft.xdr/*` resource action strings used in the role JSON files are based on the Microsoft Graph API documentation and known examples. However, Microsoft does not publish a complete canonical list.

**Before deploying to production:**

1. Run `-discover` against your tenant to get the real permission list
2. Compare the strings in your JSON files against the discovered list
3. Update any mismatched strings

The API will return an error if an invalid permission string is used, so no partial role will be created.

## State Tracking

The tool maintains a state file (`defender-urbac.state.json`) that records every role it deploys:

```json
{
  "version": 1,
  "roles": {
    "Defender - Reader": {
      "id": "api-generated-uuid",
      "hash": "sha256-of-role-definition",
      "source_file": "reader.json",
      "deployed_at": "2025-01-15T10:30:00Z"
    }
  }
}
```

**How it works:**

- On each deploy, the tool computes a SHA-256 hash of each role's `displayName` + `description` + `rolePermissions`
- If the hash matches the state, the role is **skipped** unless it was deleted from the portal (see below)
- If the hash differs or the role is new, the role is created/updated and the state is refreshed
- With `-delete`, roles in the state that no longer have a source file are deleted from Defender

**Portal drift detection:**

At the start of every deployment run, the tool fetches the current roles from the Defender portal and compares them against the local state. If a role still exists in your JSON files and state but somebody deleted it in the portal, the tool picks that up and recreates it automatically. The deployment summary shows these as `Recreated` so you can tell them apart from regular creates/updates.

If the portal query fails for whatever reason (permissions, network, etc.), drift detection is skipped and the tool falls back to hash-only tracking so it won't block your deployment.

**Commit the state file** to your repo so the team shares a consistent view of what's deployed. The state is tenant specific (contains API-generated IDs).

## CI/CD with GitHub Actions

A workflow is included at `.github/workflows/defender_urbac.yml` that:

- **Pull requests**: builds the binary and runs a **dry-run** (preview only)
- **Push to main**: builds and **deploys** the roles
- **Manual dispatch**: deploy or dry-run via the GitHub UI button

### Entra ID Setup (one-time)

1. **App registration** with Application permission `RoleManagement.ReadWrite.Defender` (admin consent granted)
2. **Federated credential** on the app registration:
   - Issuer: `https://token.actions.githubusercontent.com`
   - Subject: `repo:<org>/<repo>:ref:refs/heads/main` (adjust to match your repo)
   - Audience: `api://AzureADTokenExchange`
3. **GitHub Secrets** (or Gitea equivalents):

| Secret | Value |
|---|---|
| `AZURE_CLIENT_ID` | Application (client) ID of the app registration |
| `AZURE_TENANT_ID` | Directory (tenant) ID |

No client secret is needed - OIDC handles token exchange at runtime.

### Local Testing with Azure CLI

You can also use `-federated` locally if you're signed into the Azure CLI:

```bash
az login
./defender-urbac -federated -dry-run
```

`DefaultAzureCredential` picks up the CLI session automatically.

## Troubleshooting

| Error | Cause | Fix |
|---|---|---|
| `authentication failed` | Invalid credentials or missing consent | Check `.env` values and ensure admin consent is granted for `RoleManagement.ReadWrite.Defender` |
| `HTTP 403` | Missing Entra role or Graph permission | Ensure Global Admin or Security Admin role |
| `HTTP 404` on role definitions | Unified RBAC not activated | [Activate Unified RBAC](https://learn.microsoft.com/en-us/defender-xdr/activate-defender-rbac) in the Defender portal |
| `HTTP 400` on create | Invalid permission string | Run `-discover` to get valid strings for your tenant |
| Role already exists | Duplicate displayName | The tool handles this by updating the existing role |

## References

- [Microsoft Defender XDR Unified RBAC Overview](https://learn.microsoft.com/en-us/defender-xdr/manage-rbac)
- [Create Custom Roles](https://learn.microsoft.com/en-us/defender-xdr/create-custom-rbac-roles)
- [Permissions Reference](https://learn.microsoft.com/en-us/defender-xdr/custom-permissions-details)
- [Graph API: Create roleDefinitions](https://learn.microsoft.com/en-us/graph/api/rbacapplication-post-roledefinitions?view=graph-rest-beta)
- [Activate Unified RBAC](https://learn.microsoft.com/en-us/defender-xdr/activate-defender-rbac)
