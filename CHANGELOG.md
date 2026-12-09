# Changelog

All notable changes to `pulumi-thoth` are documented in this file.

## Unreleased

## 0.1.26 - 2026-12-09

Requires platform: v0.6.50

Bridged from Terraform provider 0.1.26. The new resources and functions need platform v0.6.50 or later; against an
older platform they fail with the server's 404. Upgrading from 0.1.25 changes no existing resource or function, so a
`pulumi preview` after the upgrade shows no difference and no replacement for resources already in a stack.

### Changed

- **Creating keys with an API key needs the `key_issuer` permission (platform v0.6.50).** A program whose provider is
  authenticated with an API key now needs that key to hold `key_issuer` to create `thoth.access.AgentApiKey`,
  `FleetApiKey` and `EndpointApiKey`. The keys it creates cannot hold `read` or `write` unless it holds them, cannot
  hold `key_issuer`, and cannot outlive it. A signed-in administrator is not affected. This is the platform's rule and
  applies to every provider version. Keys already in a stack are untouched; a later create or replacement is refused
  with `key_issuer_required`. A key that was already creating keys keeps doing so for 90 days. A signed-in org admin
  creates an issuer key with `thothctl api-keys create --organization --permission write --permission key_issuer`.

### Added

- `thoth.governance.AgentBaselineSettings` (bridged from `thoth_agent_baseline_settings`): the deviation settings
  of an agent's accepted behavioural baseline. Accepting and declining a baseline stay a person's steps.
- `thoth.governance.getAgentBaseline` (bridged from `thoth_agent_baseline`): reads the baseline, read-only.
- `thoth.governance.getToolClassRecommendations` (bridged from `thoth_tool_class_recommendations`): reads Thoth's
  advisory tool-class recommendations for an agent, read-only. It has no accepting counterpart: confirming a class
  is a person's step. Tool names and reasons are untrusted data.
- `thoth.governance.getProposals` (bridged from `thoth_proposals`): reads the proposals Thoth keeps, read-only. It has
  no accepting, declining or snoozing counterpart: those are a signed-in person's steps. Tool names and reasons are
  untrusted data.
- `thoth.governance.OrgFloor` (bridged from `thoth_org_floor`): the organisation enforcement floor, mode only. A run
  authenticated by an API key can only tighten it; lowering it, removing it, and adding or lengthening an exception need a
  signed-in org admin with a recent second factor. Exceptions are read-only. A write names the revision it read, so
  it is refused if the floor changed in between, and turning the floor on keeps the saved exceptions as they are.
  The Terraform provider refuses a key's lowering at plan time; whether a Pulumi preview reports it at preview time
  has not been verified, and the server refuses it at `pulumi up` either way. Not available: declaring an exception
  as code, and a "pending until a person approves" flow for an exception or any other loosening declared as code.
  Both are planned. Delegation and team layers are not part of this resource.
- `thoth.governance.getOrgFloor` (bridged from `thoth_org_floor`): reads the floor and its exceptions. Read-only.
- `thoth.governance.getEffectiveSettings` (bridged from `thoth_effective_settings`): reads what the layered controls resolve to for
  one registered agent (today `enforcement_mode`), which layer decided it and why. Read-only.

### Known limits

- `thoth.governance.ToolClassification`: an organization-scoped API key with the `write` permission is treated as an
  admin and needs no second factor, so a program using such a key can still declare a tool as a `read` today. Write
  declarations yourself; do not generate them from `getToolClassRecommendations` or `getProposals`, which are advice
  for a person to review.

## 0.1.25 - 2026-11-28

### Changed

- `thoth.governance.Policy`: descriptions now match the server. Every write through an API key waits for a
  person, an org admin's key included: a new rule starts `pending`, and a change to what a live rule matches
  or does puts it back to `pending`, where Thoth does not enforce it, until a signed-in org admin decides it.
  `enabled` is true for anything not disabled, so a pending rule shows no preview difference; read `status`.

### Fixed

- `thoth.governance.Agent`: `displayName`, `ownerEmail` and `approvedScope` no longer fail with an "inconsistent
  result after apply" error (bridged from `thoth_agent`).

### Added

- `thoth.access.EndpointApiKey` gains `kind`, `allowedAgents` and `allowedTools` (bridged from
  `thoth_endpoint_api_key`): `kind` accepts only `mcp_gateway`, the runtime key of the customer-hosted MCP
  gateway, which needs `permissions: ["execute"]` and both lists (exact agent ids on the endpoint; tools as
  `<upstream>__<tool>` or a prefix ending in one `*`). The Terraform provider checks the rules at plan time;
  whether a Pulumi preview reports them at preview time has not been verified. Changing any of the three
  replaces the key.
- `thoth.governance.getToolInventory` (bridged from `thoth_tool_inventory`): the workspace's tools with
  Thoth's advisory recommendation for each (risk, suggested classes, a suggested `STEP_UP` or `BLOCK`, the
  reasons and a draft rule). Read-only; it writes no class, rule or decision. Reported descriptions and
  schemas are left out of `dataJson`. Recommendations need an admin credential.
- `thoth.governance.Policy` gains `argumentConditions` (bridged from `thoth_policy`): up to five
  numeric checks on a tool's arguments, each `argument`, `operator` (`gt`, `gte`, `lt`, `lte`, `eq`),
  `value` and an optional `whenMissing`. A review or block rule fails closed on an omitted,
  non-numeric or differently spelled argument.
- `thoth.governance.DataHandling` gains `acceptLocalScan`, `acceptedScannerRulesetHashes` and `requireClientFindings`
  (bridged from `thoth_data_handling`): how Thoth treats what a client's own scan reports about argument values
  the client withheld. A report only adds holds.
- `thoth.governance.DataHandling` gains `locked` (bridged from `thoth_data_handling`, default `false`): a one-way
  lock for a workspace that handles protected health information. Locked, arguments and prompts are never kept
  as sent, and the lock cannot be lifted through Pulumi or the API. Destroying the resource leaves a locked
  workspace unchanged. Needs a server that stores the field.
- `thoth.governance.GovernanceSettings`: a binding in `secretBrokerAuthBindingsJson` may set `upstream`, the MCP
  gateway upstream it is for (bridged from `thoth_governance_settings`).
- `thoth.governance.PolicyBundle` (bridged from `thoth_policy_bundle`): a create, update or destroy made with an
  API key is held pending until a signed-in org admin approves it; the provider stops with a "pending approval"
  error that names the change id. `thoth.governance.PolicyExceptionReview` and
  `thoth.governance.PolicyChangeArtifactApply` are refused for an API key (403): a review or apply is a signed-in
  person's decision.
- `thoth.governance.TenantApprovers` resource (bridged from `thoth_tenant_approvers`): who may
  approve held actions on a workspace with no Slack workspace connected. `userIds` is a set of user IDs
  from your sign-in provider (at most 50); `revision`, `updatedBy` and `updatedAt` are outputs. Needs a signed-in admin
  session, not an API key. Destroying it saves an empty list, so nobody can approve until a new list
  is set.

## 0.1.24 - 2026-11-05

### Added

- `thoth.governance.RecipientPolicy` resource (bridged from `thoth_recipient_policy`): the
  outside-recipient guard. `mode` is `observe` (the default: Thoth records what it would hold),
  `enforce` (sends, shares and invitations addressed outside the workspace step up for approval)
  or `off`, with `internalDomains`, `allowedExternalDomains` and `allowedDestinations`. Needs the
  server from production v0.6.32 or later.
- `thoth.governance.EvidencePack` resource and `thoth.governance.getEvidencePacks` (bridged from
  `thoth_evidence_pack` and `thoth_evidence_packs`): build a signed evidence pack for a period and
  list the workspace's packs.
- `thoth.governance.getAgentObserveSummary` (bridged from `thoth_agent_observe_summary`): what
  enforcing would have changed for an agent in observe, and whether it is ready to enforce.
- `thoth.governance.AgentEnforcement` gains `afterDecline` (`raise`, the default; `stop`; or
  `quarantine`) and `afterDeclineMinutes` (5 to 1440, default 30), bridged from
  `thoth_agent_enforcement`: what a person declining one of the agent's held actions does.

### Changed

- Updated the Terraform provider bridge to `v0.1.24`.
- Every Terraform resource and data source now has a Pulumi mapping, and a test fails when one
  is added without it. The schema is regenerated, which also brings the `rulesJson` description
  on `Policy` up to date.
- Registering an agent (`thoth.governance.Agent`) needs an admin on every workspace, and setting
  its mode while registering needs a recent second factor when acting as a person; API keys are
  exempt. This is enforced by the server from production v0.6.31 or later.

### Security

- Updated `golang.org/x/net` to v0.62.0, a security update.

## 0.1.23 - 2026-10-28

Version 0.1.23 was prepared on 25 October but never published; this release contains it and everything since, bridged from Terraform provider 0.1.23.

### Added

- `thoth.governance.TeamMember` and `thoth.governance.SlackApprovals` resources (bridged from
  `thoth_team_member` and `thoth_slack_approvals`). Both need `useThothctlSession`.
- Provider configuration `useThothctlSession` (and `thothctlSessionFile`): act as the person
  signed in with `thothctl auth login`, as in the Terraform provider.
- `thoth.governance.ModelArtifact` resource and `getModelArtifacts` function (bridged from
  `thoth_model_artifact` and `thoth_model_artifacts`): the model artifact registry and its
  activation gate.
- `thoth.governance.Policy` resource (bridged from `thoth_policy`): a policy rule in dev or prod.
  A rule created with a key that is not an org admin's stays pending until an org admin approves it.
- `thoth.governance.OrgSecuritySettings` resource (bridged from `thoth_org_security_settings`):
  require a second factor, limit how long a sign-in lasts, and restrict the networks people and
  API keys may connect from.
- Updated the Terraform provider bridge to `v0.1.23`.
- `thoth.governance.Agent` resource (bridged from `thoth_agent`): registers an agent with its
  display name, owner and approved scope.

### Changed

- `thoth.governance.PolicyException.holdToken` is now secret, matching the Terraform provider.

## 0.1.22 - 2026-10-24

### Added

- Updated the Terraform provider bridge to `v0.1.22`, adding the resources below.
- `thoth.governance.SiemDecisionStream` resource (bridged from `thoth_siem_decision_stream`):
  which enforcement decisions are sent to the workspace's SIEM destination.
- `thoth.governance.ToolClassification` gains optional `targetSensitivity` and
  `actingPrivilege`, sent with each decision in the SIEM decision stream.
- `thoth.governance.AgentEnforcement` resource (bridged from `thoth_agent_enforcement`): an
  agent's mode, `observe` or `enforce`.
- Updated the build default and plugin installation example to `0.1.22`.

## 0.1.21 - 2026-10-24

### Added

- Updated the Terraform provider bridge to `v0.1.21`: the `thoth.governance.DataHandling` resource
  (what Thoth keeps of tool arguments and prompts; defaults hash arguments, drop prompts)
  and the `thoth.governance.getDecisions` function (recorded enforcement decisions with the decisions
  view filters).
- Updated the build default and plugin installation example to `0.1.21`.

## 0.1.20 - 2026-10-23

### Fixed

- A trial or self-serve workspace (a 32-character workspace ID as `tenant_id`) now
  reaches `https://api.atensecurity.com` when `apiBaseUrl` is omitted. Before, the
  provider derived `https://grid.<workspace-id>.atensecurity.com`, which exists only
  for dedicated tenants. Dedicated tenants are unchanged.

## 0.1.19 - 2026-10-19

### Changed

- Updated the Terraform provider bridge to `v0.1.19`, including optional
  agent-scoped tool classifications and the webhook, SIEM and PAM secret
  readback fixes. Redacted credentials preserve configured state rather than
  causing repeated updates. Imported redacted credentials remain unset until
  explicitly configured.
- Updated the build default and plugin installation example to `0.1.19`.

## 0.1.18 - 2026-10-18

### Added

- Bridged the Terraform provider's 0.1.18 surface. `PackAssignment` accepts the
  governance profiles `safe-default`, `coding-agent`, `finance-operations` and
  `customer-support` as `packId`, with `profileVersion` to pin the version and
  `profileParametersJson` for paid-plan parameters. While `profileVersion` is
  set, profile changes made through the resource are approved. See the
  `terraform-provider-thoth` 0.1.18 changelog for details.

### Changed

- Updated Terraform provider bridge dependency pin to
  `github.com/atensecurity/terraform-provider-thoth v0.1.18`.
- Bumped Pulumi release defaults/docs to `0.1.18`:
  - `Makefile` default `VERSION`
  - plugin install command in `docs/installation-configuration.md`

### Upgrade note

Profiles need a Thoth service with agent profiles. Trial tenants can choose one
profile and cannot set parameters. Removing a profile assignment returns the
agent to `safe-default`, and `safe-default` itself cannot be removed. Compliance
pack assignments are unchanged.

## 0.1.17 - 2026-10-16

### Added

- Bridged the Terraform provider's 0.1.17 surface. `governance.ToolClassification`
  declares the reviewed effects of one exact tool name (`read`, `write`,
  `delete`, `execute`, `export`, `external_call`, `bulk_operation`,
  `credential_access`, `sensitive_data_access`). The enforcer classifies calls to
  that tool from the declaration; request bodies cannot set classes. See the
  `terraform-provider-thoth` 0.1.17 changelog for details.

### Changed

- Updated Terraform provider bridge dependency pin to
  `github.com/atensecurity/terraform-provider-thoth v0.1.17`.
- Bumped Pulumi release defaults/docs to `0.1.17`:
  - `Makefile` default `VERSION`
  - plugin install command in `docs/installation-configuration.md`

### Security

- Updated indirect dependencies, including `golang.org/x/net`,
  `golang.org/x/crypto` and `golang.org/x/mod`.

### Upgrade note

`ToolClassification` needs a Thoth service that serves
`/:tenant-id/thoth/tool-classifications`. Against an older service, the update
fails. Every other resource is unchanged.

## 0.1.16 - 2026-09-18

### Added

- Bridged the Terraform provider's 0.1.16 surface. `GovernanceSettings` gains the
  executable compliance declaration (`declaredRegulatoryRegimes`,
  `complianceEnforcementMode`) with computed canonical regimes, coverage,
  revision and propagation bound, and `McpVendor` gains manifest signature,
  capability, runtime identity and egress attributes. See the
  `terraform-provider-thoth` 0.1.16 changelog for the full surface and its
  upgrade note.

### Changed

- Updated Terraform provider bridge dependency pin to
  `github.com/atensecurity/terraform-provider-thoth v0.1.16`.
- Bumped Pulumi release defaults/docs to `0.1.16`:
  - `Makefile` default `VERSION`
  - plugin install command in `docs/installation-configuration.md`

### Upgrade note

Applying a compliance declaration requires a running enforcer that reports the
same catalogue and evaluator identity the bridged provider pins and reports
transactional declaration support. Otherwise the update fails with
`Compliance capability mismatch` and changes nothing. A service with tenant
declarations disabled refuses these fields by design; every other resource is
unaffected.

## 0.1.15 - 2026-07-23

### Changed

- Updated Terraform provider bridge dependency pin to
  `github.com/atensecurity/terraform-provider-thoth v0.1.15`.
- Bumped Pulumi release defaults/docs to `0.1.15`:
  - `Makefile` default `VERSION`
  - plugin install command in `docs/installation-configuration.md`

### Fixed

- Updated docs for Pulumi Registry lint compatibility:
  - extensionless internal cross-link in `docs/_index.md`
  - markdown SDK links (no bare URLs) in
    `docs/installation-configuration.md`

## 0.1.14 - 2026-07-10

### Fixed

- Added required YAML front-matter blocks to:
  - `docs/_index.md`
  - `docs/installation-configuration.md`
- This unblocks Pulumi registry metadata generation (`resourcedocsgen metadata from-github`)
  and future nightly community-package refreshes.

## 0.1.13 - 2026-07-09

### Changed

- Updated Terraform provider bridge dependency pin to
  `github.com/atensecurity/terraform-provider-thoth v0.1.13`.
- Bumped Pulumi release defaults/examples to `0.1.13`:
  - `Makefile` default `VERSION`
  - README release line and manual plugin-install command docs
  - Node.js and .NET example package references
- Updated Pulumi bridge language metadata so Node.js SDK publishing is declared
  as `@atensec/pulumi-thoth` (matching npm publication and registry install
  instructions).
- Corrected .NET namespace configuration to avoid doubled NuGet identity
  rendering in generated metadata/docs.
- Added explicit plugin download URL + bridge metadata wiring in provider
  metadata for release consistency.

### Added

- Added complete cross-language examples under `examples/` for Node.js, Python,
  and .NET with matching stack config templates.
- Added code examples to `docs/_index.md` for Node.js, Python, and .NET quick
  starts.

## 0.1.12 - 2026-06-10

### Changed

- Updated Terraform provider bridge dependency pin to
  `github.com/atensecurity/terraform-provider-thoth v0.1.12`.
- Bumped Pulumi release defaults/examples to `0.1.12`:
  - `Makefile` default `VERSION`
  - Node.js example package dependency (`@atensec/pulumi-thoth`)

### Added

- Pulumi bridge now exposes Terraform `0.1.12` MCP vendor registry and catalog
  verification surfaces:
  - `McpVendor` resource
  - `getMcpVendors` data source
  - `McpCatalogVerify` resource
  - `getMcpInventoryReport` data source

### Fixed

- Inherited Terraform `0.1.12` stabilization for MCP vendor `hostPatterns`
  ordering so Pulumi up/refresh operations converge deterministically when API
  response ordering differs.

## 0.1.11 - 2026-05-11

### Changed

- Updated Terraform provider bridge dependency pin to
  `github.com/atensecurity/terraform-provider-thoth v0.1.11`.
- Bumped Pulumi release defaults/examples to `0.1.11`:
  - `Makefile` default `VERSION`
  - Node.js example package dependency (`@atensec/pulumi-thoth`)

### Added

- Pulumi provider requests now inherit Terraform `0.1.11` provisioning
  attribution metadata headers to classify IaC-managed policy bundles in
  governance inventory and stats surfaces.

## 0.1.10 - 2026-05-11

### Changed

- Updated Terraform provider bridge dependency pin to
  `github.com/atensecurity/terraform-provider-thoth v0.1.10`.
- Bumped Pulumi release defaults/examples to `0.1.10`:
  - `Makefile` default `VERSION`
  - Node.js example package dependency (`@atensec/pulumi-thoth`)

### Fixed

- Pulumi bridge now inherits Terraform `0.1.10` evidence backfill endpoint
  compatibility handling for mixed GovAPI deployments.

## 0.1.9 - 2026-05-11

### Changed

- Updated Terraform provider bridge dependency pin to
  `github.com/atensecurity/terraform-provider-thoth v0.1.9`.
- Bumped Pulumi release defaults/examples to `0.1.9`:
  - `Makefile` default `VERSION`
  - Node.js example package dependency (`@atensec/pulumi-thoth`)

## 0.1.8 - 2026-05-10

### Changed

- Updated Terraform provider bridge dependency pin to
  `github.com/atensecurity/terraform-provider-thoth v0.1.8`.
- Bumped Pulumi release defaults/examples to `0.1.8`:
  - `Makefile` default `VERSION`
  - Node.js example package dependency (`@atensec/pulumi-thoth`)

## 0.1.7 - 2026-05-10

### Added

- Terraform parity note for endpoint inventory management:
  - upstream Terraform provider now exposes `thoth_endpoint` for endpoint
    registration/update flows used by scoped key tests.

### Fixed

- Pulumi bridge inherits Terraform provider `0.1.7` drift/stability fixes for:
  - `BrowserPolicy` server-managed audit/version fields (`version`,
    `createdBy`, `updatedBy`) no longer causing post-apply state drift when
    unset in config.
  - `MdmProvider.configJson` sensitive-state round-trip consistency when backend
    responses redact or normalize provider config payloads.
- Trantor bootstrap example surfaces now reflect stable default behavior for
  environment-dependent probes and corrected OPA policy examples.

### Changed

- Documented GovAPI Cedar runtime validation compatibility behavior for bridged
  policy bundle workflows (Cedar syntax is validated at GovAPI write-time; CLI
  runtime validation remains best-effort by deployment environment).
- Bumped Pulumi release defaults/examples to `0.1.7`:
  - `Makefile` default `VERSION`
  - Node.js example package dependency (`@atensec/pulumi-thoth`)
- Added Pulumi resource mapping for Terraform `thoth_endpoint` so tfgen/schema
  generation succeeds against Terraform provider `v0.1.7`.

## 0.1.6 - 2026-05-10

### Added

- AIRS billing report artifact data source bridge mappings for Terraform parity:
  - `thoth_billing_artifacts` -> `billing/getArtifacts`
  - `thoth_billing_artifact` -> `billing/getArtifact`

### Changed

- Updated Terraform provider bridge dependency pin to
  `github.com/atensecurity/terraform-provider-thoth v0.1.6`.
- Updated Pulumi provider bridge metadata to expose monthly billing artifact
  lookup/listing surfaces in the billing module.
- Regenerated Pulumi schema/SDK surfaces to reflect governance updates in this branch:
  - explicit regulatory regimes on governance settings
  - policy bundle surfaces aligned to mode-based behavior
- Refreshed Pulumi release defaults/examples to `0.1.6`:
  - `Makefile` default `VERSION`
  - Node.js example package dependency (`@atensec/pulumi-thoth`)
  - Runbook install commands for Node.js/Python quickstarts

### Breaking Changes

- Removed environment-scoped policy bundle inputs from bridged policy bundle APIs.

## 0.1.5 - 2026-05-09

### Changed

- Updated Terraform provider dependency pin to `github.com/atensecurity/terraform-provider-thoth v0.1.5`.
- Refreshed Pulumi provider release defaults/examples to `0.1.5` for aligned publish automation:
  - `Makefile` default `VERSION`
  - Node.js example package dependency (`@atensec/pulumi-thoth`)
  - Public docs stable release marker

## 0.1.4 - 2026-05-06

### Added

- Bridged coverage for the latest Terraform provider parity surface, including:
  - API key inventory (`getApiKeys`)
  - Scope-specific API key resources (`FleetApiKey`, `EndpointApiKey`, `AgentApiKey`)
  - Focused tenant settings resources (`GovernanceSettings`, `WebhookSettings`,
    `SiemSettings`, `PamSettings`)
  - Fleet lifecycle helpers (`getFleet`, `getFleets`, `getEndpoints`, `getEndpointStats`)
  - Governance evidence reads (`getEvidenceBundle`, `getEvidenceChain`, `getEvidenceVerify`)
  - MDM and browser inventory helpers (`getProviders`, `getPolicies`, `getEnrollments`)

### Removed

- Deprecated legacy `TenantSettings` resource from the Pulumi bridge.
  Use `GovernanceSettings`, `WebhookSettings`, `SiemSettings`, and `PamSettings`.
- Deprecated legacy `ApiKey` resource from the Pulumi bridge.
  Use `FleetApiKey`, `EndpointApiKey`, and `AgentApiKey`.

### Changed

- Updated Terraform provider dependency pin to `github.com/atensecurity/terraform-provider-thoth v0.1.4`.
- Updated Pulumi provider module resolution to use the monorepo-local
  `terraform-provider-thoth` module during CI/schema generation
  (provider `go.mod` replace override), preventing tfgen/bridge drift against
  published provider lag.
- Regenerated Pulumi package schema against the current in-repo Terraform provider
  implementation.
- Regenerated Pulumi schema after removing deprecated resource mappings.
- Pack assignment resource split remains unchanged (`PackAssignment` and
  `PackAssignmentBulk` stay separate).
- MDM/browser resources remain unified multi-provider resources until provider-
  specific typed contracts are exposed upstream.

### Compatibility

- This release intentionally removes deprecated resources because the provider
  is not yet in production customer use.

## 0.1.3 - 2026-05-05

### Changed

- Updated module resolution to consume published `terraform-provider-thoth v0.1.3`
  (removed local replace override in provider `go.mod`).
- Refreshed provider dependency locks in `go.sum` against the released Terraform provider.

### Compatibility

- Maintains dual-auth support inherited from Terraform provider (`THOTH_API_KEY` and bearer token flows).
- No breaking provider token or schema renames.

## 0.1.2 - 2026-05-05

### Changed

- Updated the bridged Terraform dependency to `terraform-provider-thoth v0.1.3`.
- Regenerated Pulumi schema and SDK outputs against the latest Terraform provider surface.
- Clarified release guidance and examples for both supported auth patterns.

### Compatibility

- Pulumi provider continues to support both auth methods through bridged provider config:
  admin bearer token and org-level API key (`THOTH_API_KEY` env workflow supported).
- No breaking resource token renames in this release.

## 0.1.1 - 2026-05-03

### Changed

- Hardened packaging and release automation for public provider publication.
- Refreshed generated SDK assets and release metadata for deterministic builds.

## 0.1.0 - 2026-05-02

### Added

- Official `thoth` Pulumi provider bridged from `terraform-provider-thoth`.
- Provider binaries (`pulumi-resource-thoth`) and tfgen entrypoint (`pulumi-tfgen-thoth`).
- Node.js and Python provider-native examples.

### Changed

- Added monorepo publish workflow for signed tag release automation.
- Added public release workflow and GoReleaser packaging for Pulumi plugin artifacts.
