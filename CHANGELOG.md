# Changelog

All notable changes to `pulumi-thoth` are documented in this file.

## 0.1.32 - 2026-12-27

Built from `terraform-provider-thoth` 0.1.32. Works with platform v0.6.63 or later.

### Fixed

- `PolicyBundle`: `framework` in lower case, and `status` of `paused` or `disabled`, work.
- `Vendor`: a new vendor without `manifestSignatureStatus` is registered as `pending`, where it was refused.
- `PolicyException`: `requestedBy` keeps the value you configure.
- Settings you leave out take the value Thoth reports.

## 0.1.31 - 2026-12-26

Built from `terraform-provider-thoth` 0.1.31. Upgrade with platform v0.6.63 or later, which agent owners and the
organisation's limits need.

### Added

- `thoth.governance.AgentOwners`: the people who own one agent, bridged from the Terraform resource `thoth_agent_owners`. A
  signed-in org admin with a recent second factor chooses them; an API key is refused. Needs the Enterprise plan.
- `thoth.governance.OrgLimits` and `thoth.governance.getOrgLimits`: the organisation's limits, which apply to every agent
  that enforces, bridged from the Terraform resource and data source `thoth_org_limits`. An update with an organisation API
  key can add a limit or lower an amount; removing or raising one needs a signed-in org admin with a recent second factor.
- `thoth.governance.getEffectiveSettings`: `orgLimits` lists the limits as they apply to the agent.
- `thoth.governance.getScopedExceptions`: what approvals let agents do again without asking, bridged from the Terraform
  data source `thoth_scoped_exceptions`. Needs platform v0.6.62.

### Deprecated

- `thoth.governance.GovernanceSettings`: `shadowLow`, `shadowMedium`, `shadowHigh` and `shadowCritical` have no effect.
  Thoth uses its own built-in defaults for agents that are not registered. Removing the four properties changes no
  decision.

## 0.1.30 - 2026-12-25

Built from `terraform-provider-thoth` 0.1.30. Upgrade with platform v0.6.60, which accepts `after_class` and
`action_classes` in a policy rule.

### Added

- `thoth.governance.getPolicyArmingTools`: which declared tools arm a policy rule that carries `after_class`, bridged
  from the Terraform data source `thoth_policy_arming_tools`. A `thoth.Policy` rule's `rulesJson` can carry
  `after_class` (today `sensitive_data_access`); it works by the class declared for a tool.
- A `thoth.Policy` rule's `rulesJson` can carry `action_classes`, a rule that matches every call to a tool the workspace
  declared with one of the listed classes, for example `block` for one agent on `sensitive_data_access`. It works by tool
  class, not data. Needs platform v0.6.60.

### Fixed

- The organization key file and the admin sign-in file are read the way `thothctl` reads them: the bare value, or the
  JSON file `thothctl` saves. Before, the whole JSON file was sent as the key. A file that cannot be used now stops the
  update with an error that names the file and never shows its contents.

## 0.1.29 - 2026-12-13

Built from `terraform-provider-thoth` 0.1.29. Upgrade with platform v0.6.56: when an API key's change would loosen
security, Thoth holds it for a signed-in admin, and an update now stops with an error that names the pending
change and how to approve it, instead of reporting an inconsistent result. Credentials for MDM and browser providers
can only be changed by a signed-in admin.

## 0.1.28 - 2026-12-12

Upgrade with platform v0.6.54. This release carries the Terraform provider 0.1.28 change to how
`thoth.governance.AgentEnforcement` is deleted and its new setting; the other notes describe what that platform release
does.

### Added

- `thoth.governance.OrgSecuritySettings`: `heldActionSlackApproval` shows whether approving held actions from Slack is
  on for a customer-hosted deployment, and can be set to `require_fresh_sign_in` to turn it off. Turning it on
  (`allow`) is a signed-in org admin's decision with a fresh sign-in; Thoth refuses it from an API key. Left out, the
  current value is kept.

### Changed

- **`thoth.governance.AgentEnforcement`: `enforce` needs an approved scope.** Thoth now refuses `enforce` for an agent
  with no approved scope, because every one of its calls would be refused. The update fails with
  `agent_scope_required_for_enforce` and says what to set: an `approvedScope` on its `thoth.governance.Agent`, or a
  policy that grants `allowedTools`. Deleting the resource for such an agent no longer fails: the agent keeps its
  current mode and the provider warns.
- **`thoth.browser.Policy`: a policy in `monitor` (the default) blocks nothing.** Thoth compiles it to an
  empty policy (`compiledPolicyJson` is `{}`), and `thothctl browser sync` prints the extensions it would block and
  writes nothing to the browser. Set `enforcementMode` to `enforce` for the policy to be applied.

- **`thoth.governance.Agent`: a brand-new agent starts in `observe`.** A new agent that Thoth has never governed (no
  policy, endpoint, discovered record or decision), created without a `thoth.governance.AgentEnforcement`, now starts
  in `observe` (Thoth records what enforcing would decide and allows every action), or in `enforce` when the
  workspace's organisation floor requires it. It used to run its default policy, which enforces, so an agent with no
  approved scope had every call refused. Any other agent keeps its policy and mode.

## 0.1.27 - 2026-12-11

Upgrade before or with platform v0.6.53. The provider changes how it reads one resource; the other notes describe what
that platform release refuses from an API key, so an update that loosened these settings with a key now fails.

### Changed

- **`thoth.governance.Policy`: a change to an active rule no longer takes it out of enforcement.** With platform
  v0.6.53, an API key's change to an active rule waits beside it as a pending replacement, and the active rule keeps
  enforcing its current content until a signed-in org admin approves the change. The provider reads such a rule with
  the new content and `status` `pending`, so `pulumi up` and the next `pulumi preview` show no difference. Upgrade the
  provider before or with that platform release.
- **`thoth.fleet.Endpoint` with an API key: a looser value is refused, never dropped (platform v0.6.53).** A new
  endpoint starts in `enforce`; `enforcementMode` may only tighten, `status` may only be `online` or `offline`, and
  `agentIds` may only keep or remove agents. A looser value fails with 403 `key_loosening_needs_person`; a signed-in
  org admin with a recent second factor makes that change.
- **`thoth.governance.AgentEnforcement`: `afterDecline` may only get stricter with an API key (platform v0.6.53).**
  `raise` < `stop` < `quarantine`, and a shorter `afterDeclineMinutes` is softer.

### Added

- **`thoth.access.FleetApiKey` can create a fleet enrolment key (platform v0.6.53).** Set `permissions: ["enroll"]`,
  with no other permission. The key only lets a machine in that fleet add itself to your endpoint inventory, together
  with its agent key, with `thoth hook enrol` in `thoth` 0.4.5 on a dedicated or customer-hosted deployment.

## 0.1.26 - 2026-12-09

Requires platform: v0.6.50

The new resources and functions need platform v0.6.50 or later. Upgrading from 0.1.25 changes no
existing resource or function.

### Changed

- **Creating keys with an API key needs the `key_issuer` permission (platform v0.6.50).** A program
  whose provider is authenticated with an API key now needs that key to hold `key_issuer` to create
  `thoth.access.AgentApiKey`, `FleetApiKey` and `EndpointApiKey`. A signed-in administrator is not
  affected, and keys already in a stack are untouched. A signed-in org admin creates an issuer key
  with `thothctl api-keys create --organization --permission write --permission key_issuer`.

### Added

- `thoth.governance.AgentBaselineSettings`: the deviation settings of an agent's accepted
  behavioural baseline. Accepting and declining a baseline stay a person's steps.
- `thoth.governance.getAgentBaseline`: reads the baseline, read-only.
- `thoth.governance.getToolClassRecommendations` and `thoth.governance.getProposals`: read Thoth's
  advisory tool-class recommendations, read-only. Confirming a class is a person's step.
- `thoth.governance.OrgFloor` and `thoth.governance.getOrgFloor`: manage and read the organisation
  enforcement floor. A run authenticated by an API key can only tighten it.
- `thoth.governance.getEffectiveSettings`: reads what the layered controls resolve to for one
  registered agent, and which layer decided it.

## 0.1.25 - 2026-11-28

### Changed

- `thoth.governance.Policy`: every write through an API key waits for a person. A new rule starts
  `pending`, and Thoth does not enforce it until a signed-in org admin decides it; read `status`.
- `thoth.governance.PolicyBundle`: a create, update or destroy made with an API key is held pending
  until a signed-in org admin approves it. `thoth.governance.PolicyExceptionReview` and
  `thoth.governance.PolicyChangeArtifactApply` are refused for an API key.

### Fixed

- `thoth.governance.Agent`: `displayName`, `ownerEmail` and `approvedScope` no longer fail with an
  "inconsistent result after apply" error.

### Added

- `thoth.access.EndpointApiKey` gains `kind`, `allowedAgents` and `allowedTools`, which issue the
  runtime key of the customer-hosted MCP gateway.
- `thoth.governance.getToolInventory`: the workspace's tools with Thoth's advisory recommendation
  for each. Read-only.
- `thoth.governance.Policy` gains `argumentConditions`: numeric checks on a tool's arguments.
- `thoth.governance.DataHandling` gains `locked`, a one-way lock for a workspace that handles
  protected health information, and `acceptLocalScan`, `acceptedScannerRulesetHashes` and
  `requireClientFindings` for a client's own scan.
- `thoth.governance.TenantApprovers` resource: who may approve held actions on a workspace with no
  Slack workspace connected. Needs a signed-in admin session, not an API key.
- `thoth.governance.GovernanceSettings`: a binding in `secretBrokerAuthBindingsJson` may set
  `upstream`.

## 0.1.24 - 2026-11-05

### Added

- `thoth.governance.RecipientPolicy` resource: the outside-recipient guard. Needs platform v0.6.32
  or later.
- `thoth.governance.EvidencePack` resource and `thoth.governance.getEvidencePacks`: build a signed
  evidence pack for a period and list the workspace's packs.
- `thoth.governance.getAgentObserveSummary`: what enforcing would have changed for an agent in
  observe, and whether it is ready to enforce.
- `thoth.governance.AgentEnforcement` gains `afterDecline` and `afterDeclineMinutes`: what a person
  declining one of the agent's held actions does.

### Changed

- Every Terraform resource and data source now has a Pulumi mapping.
- Registering an agent (`thoth.governance.Agent`) needs an admin on every workspace, from platform
  v0.6.31.

### Security

- Updated `golang.org/x/net`, a security update.

## 0.1.23 - 2026-10-28

### Added

- `thoth.governance.TeamMember` and `thoth.governance.SlackApprovals` resources. Both need
  `useThothctlSession`.
- Provider configuration `useThothctlSession` (and `thothctlSessionFile`): act as the person signed
  in with `thothctl auth login`.
- `thoth.governance.ModelArtifact` resource and `getModelArtifacts` function: the model artifact
  registry and its activation gate.
- `thoth.governance.Policy` resource: a policy rule in dev or prod.
- `thoth.governance.OrgSecuritySettings` resource: require a second factor, limit how long a sign-in
  lasts, and restrict the networks people and API keys may connect from.
- `thoth.governance.Agent` resource: registers an agent with its display name, owner and approved
  scope.

### Changed

- `thoth.governance.PolicyException.holdToken` is now secret, matching the Terraform provider.

## 0.1.22 - 2026-10-24

### Added

- `thoth.governance.SiemDecisionStream` resource: which enforcement decisions are sent to the
  workspace's SIEM destination.
- `thoth.governance.ToolClassification` gains optional `targetSensitivity` and `actingPrivilege`.
- `thoth.governance.AgentEnforcement` resource: an agent's mode, `observe` or `enforce`.

## 0.1.21 - 2026-10-24

### Added

- `thoth.governance.DataHandling` resource: what Thoth keeps of tool arguments and prompts.
- `thoth.governance.getDecisions` function: recorded enforcement decisions, with filters.

## 0.1.20 - 2026-10-23

### Fixed

- A trial or self-serve workspace now reaches `https://api.atensecurity.com` when `apiBaseUrl` is
  omitted. Dedicated tenants are unchanged.

## 0.1.19 - 2026-10-19

### Changed

- Optional agent-scoped tool classifications, and the webhook, SIEM and PAM secret readback fixes
  from Terraform provider 0.1.19.

## 0.1.18 - 2026-10-18

### Added

- `PackAssignment` accepts the governance profiles `safe-default`, `coding-agent`,
  `finance-operations` and `customer-support` as `packId`, with `profileVersion` to pin the version
  and `profileParametersJson` for paid-plan parameters.

### Upgrade note

Profiles need a Thoth service with agent profiles. Trial tenants can choose one profile and cannot set
parameters. Removing a profile assignment returns the agent to `safe-default`.

## 0.1.17 - 2026-10-16

### Added

- `governance.ToolClassification` declares the reviewed effects of one exact tool name (`read`,
  `write`, `delete`, `execute`, `export`, `external_call`, `bulk_operation`, `credential_access`,
  `sensitive_data_access`).

### Security

- Updated indirect dependencies, including `golang.org/x/net`, `golang.org/x/crypto` and
  `golang.org/x/mod`.

### Upgrade note

`ToolClassification` needs a Thoth service that supports tool classifications. Every other resource is
unchanged.

## 0.1.16 - 2026-09-18

### Added

- `GovernanceSettings` gains the executable compliance declaration (`declaredRegulatoryRegimes`,
  `complianceEnforcementMode`), and `McpVendor` gains manifest signature, capability, runtime
  identity and egress attributes.

### Upgrade note

Applying a compliance declaration requires a Thoth service that supports it. Otherwise the update fails
with `Compliance capability mismatch` and changes nothing. Every other resource is unaffected.

## 0.1.15 - 2026-07-23

Maintenance release.

## 0.1.14 - 2026-07-10

Maintenance release.

## 0.1.13 - 2026-07-09

### Changed

- The Node.js SDK is published as `@atensec/pulumi-thoth`.

### Added

- Cross-language examples for Node.js, Python and .NET.

## 0.1.12 - 2026-06-10

### Added

- MCP vendor registry and catalog verification: `McpVendor` and `McpCatalogVerify` resources, and
  `getMcpVendors` and `getMcpInventoryReport` data sources.

### Fixed

- MCP vendor `hostPatterns` ordering no longer causes differences on up or refresh.

## 0.1.11 - 2026-05-11

### Changed

- Updated the Terraform provider bridge to `v0.1.11`.

### Added

- Provider requests now identify themselves, so policy bundles managed as code are recognisable in
  Thoth.

## 0.1.10 - 2026-05-11

### Changed

- Updated the Terraform provider bridge to `v0.1.10`.

### Fixed

- Improved evidence backfill compatibility across Thoth service versions.

## 0.1.9 - 2026-05-11

Maintenance release. Updated the Terraform provider bridge to `v0.1.9`.

## 0.1.8 - 2026-05-10

Maintenance release. Updated the Terraform provider bridge to `v0.1.8`.

## 0.1.7 - 2026-05-10

### Fixed

- `BrowserPolicy` fields `version`, `createdBy` and `updatedBy` no longer cause state drift after
  apply.
- `MdmProvider.configJson` keeps a consistent state.

### Changed

- Added the Pulumi resource for Terraform `thoth_endpoint`.

## 0.1.6 - 2026-05-10

### Added

- Billing report artifact data sources: `billing/getArtifacts` and `billing/getArtifact`.

### Changed

- Updated the Terraform provider bridge to `v0.1.6`, with explicit regulatory regimes on governance
  settings and mode-based policy bundles.

### Breaking Changes

- Removed environment-scoped policy bundle inputs from bridged policy bundle APIs.

## 0.1.5 - 2026-05-09

Maintenance release. Updated the Terraform provider bridge to `v0.1.5`.

## 0.1.4 - 2026-05-06

### Added

- API key inventory (`getApiKeys`) and scope-specific API key resources (`FleetApiKey`,
  `EndpointApiKey`, `AgentApiKey`).
- Focused settings resources (`GovernanceSettings`, `WebhookSettings`, `SiemSettings`,
  `PamSettings`).
- Fleet, evidence, MDM and browser read functions (`getFleet`, `getFleets`, `getEndpoints`,
  `getEndpointStats`, `getEvidenceBundle`, `getEvidenceChain`, `getEvidenceVerify`, `getProviders`,
  `getPolicies`, `getEnrollments`).

### Removed

- `TenantSettings`. Use `GovernanceSettings`, `WebhookSettings`, `SiemSettings` and `PamSettings`.
- `ApiKey`. Use `FleetApiKey`, `EndpointApiKey` and `AgentApiKey`.

### Changed

- Updated the Terraform provider bridge to `v0.1.4`.

## 0.1.3 - 2026-05-05

### Changed

- Updated the Terraform provider bridge to `v0.1.3`.

### Compatibility

- Both auth methods remain supported (`THOTH_API_KEY` and bearer token). No breaking changes.

## 0.1.2 - 2026-05-05

### Changed

- Updated the Terraform provider bridge to `v0.1.3`.

### Compatibility

- Both auth methods remain supported: admin bearer token and org-level API key. No breaking resource
  renames in this release.

## 0.1.1 - 2026-05-03

Maintenance release.

## 0.1.0 - 2026-05-02

### Added

- Official `thoth` Pulumi provider bridged from `terraform-provider-thoth`.
- Node.js and Python examples.
