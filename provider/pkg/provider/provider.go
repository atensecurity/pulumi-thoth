package provider

import (
	"fmt"

	pftfbridge "github.com/pulumi/pulumi-terraform-bridge/v3/pkg/pf/tfbridge"
	"github.com/pulumi/pulumi-terraform-bridge/v3/pkg/tfbridge"
	"github.com/pulumi/pulumi/sdk/v3/go/common/tokens"

	"github.com/atensecurity/pulumi-thoth/provider/pkg/version"
	"github.com/atensecurity/terraform-provider-thoth/pkg/providerfactory"
)

const (
	mainPkg = "thoth"
)

func makeMember(mod, mem string) tokens.ModuleMember {
	return tfbridge.MakeMember(mainPkg, mod, mem)
}

func makeType(mod, typ string) tokens.Type {
	return tfbridge.MakeType(mainPkg, mod, typ)
}

func makeResource(mod, res string) tokens.Type {
	return tfbridge.MakeResource(mainPkg, mod, res)
}

func makeDataSource(mod, name string) tokens.ModuleMember {
	return tfbridge.MakeDataSource(mainPkg, mod, name)
}

// Provider returns the Pulumi bridge definition for terraform-provider-thoth.
func Provider() tfbridge.ProviderInfo {
	tfProvider := providerfactory.New(version.Version)()

	return tfbridge.ProviderInfo{
		Name:        "thoth",
		DisplayName: "Thoth",
		P:           pftfbridge.ShimProvider(tfProvider),
		Description: "Pulumi provider for Aten Security Thoth AI governance control plane.",
		Keywords: []string{
			"pulumi",
			"thoth",
			"atensecurity",
			"category/utility",
			"governance",
			"ai",
		},
		License:           "Apache-2.0",
		LogoURL:           "https://raw.githubusercontent.com/atensecurity/pulumi-thoth/main/docs/logo.png",
		Homepage:          "https://atensecurity.com",
		Repository:        "https://github.com/atensecurity/pulumi-thoth",
		Publisher:         "Aten Security",
		Version:           version.Version,
		GitHubOrg:         "atensecurity",
		PluginDownloadURL: PluginDownloadURL(),
		Resources: map[string]*tfbridge.ResourceInfo{
			"thoth_billing_overage_cap": {Tok: makeResource("billing", "OverageCap")},
			"thoth_governance_settings": {Tok: makeResource("governance", "GovernanceSettings")},
			"thoth_data_handling":       {Tok: makeResource("governance", "DataHandling")},
			"thoth_webhook_settings":    {Tok: makeResource("governance", "WebhookSettings")},
			"thoth_siem_settings":       {Tok: makeResource("governance", "SiemSettings")},
			"thoth_siem_decision_stream": {
				Tok: makeResource("governance", "SiemDecisionStream"),
			},
			"thoth_agent_enforcement": {
				Tok: makeResource("governance", "AgentEnforcement"),
			},
			"thoth_agent_baseline_settings": {
				Tok: makeResource("governance", "AgentBaselineSettings"),
			},
			"thoth_agent": {
				Tok: makeResource("governance", "Agent"),
			},
			"thoth_team_member": {
				Tok: makeResource("governance", "TeamMember"),
			},
			"thoth_slack_approvals": {
				Tok: makeResource("governance", "SlackApprovals"),
			},
			"thoth_tenant_approvers": {
				Tok: makeResource("governance", "TenantApprovers"),
			},
			"thoth_agent_owners": {
				Tok: makeResource("governance", "AgentOwners"),
			},
			"thoth_model_artifact": {
				Tok: makeResource("governance", "ModelArtifact"),
			},
			"thoth_org_security_settings": {
				Tok: makeResource("governance", "OrgSecuritySettings"),
			},
			"thoth_org_floor": {
				Tok: makeResource("governance", "OrgFloor"),
			},
			"thoth_org_limits": {
				Tok: makeResource("governance", "OrgLimits"),
			},
			"thoth_recipient_policy": {
				Tok: makeResource("governance", "RecipientPolicy"),
			},
			"thoth_pam_settings":     {Tok: makeResource("governance", "PamSettings")},
			"thoth_policy":           {Tok: makeResource("governance", "Policy")},
			"thoth_policy_sync":      {Tok: makeResource("governance", "PolicySync")},
			"thoth_policy_bundle":    {Tok: makeResource("governance", "PolicyBundle")},
			"thoth_policy_exception": {Tok: makeResource("governance", "PolicyException")},
			"thoth_policy_exception_review": {
				Tok: makeResource("governance", "PolicyExceptionReview"),
			},
			"thoth_policy_change_artifact_apply": {
				Tok: makeResource("governance", "PolicyChangeArtifactApply"),
			},
			"thoth_approval_decision":   {Tok: makeResource("governance", "ApprovalDecision")},
			"thoth_tool_classification": {Tok: makeResource("governance", "ToolClassification")},
			"thoth_pack_assignment":     {Tok: makeResource("governance", "PackAssignment")},
			"thoth_pack_assignment_bulk": {
				Tok: makeResource("governance", "PackAssignmentBulk"),
			},
			"thoth_webhook_test":      {Tok: makeResource("governance", "WebhookTest")},
			"thoth_evidence_backfill": {Tok: makeResource("governance", "EvidenceBackfill")},
			"thoth_evidence_pack":     {Tok: makeResource("governance", "EvidencePack")},
			"thoth_decision_field_backfill": {
				Tok: makeResource("governance", "DecisionFieldBackfill"),
			},
			"thoth_fleet_api_key":    {Tok: makeResource("access", "FleetApiKey")},
			"thoth_endpoint_api_key": {Tok: makeResource("access", "EndpointApiKey")},
			"thoth_agent_api_key":    {Tok: makeResource("access", "AgentApiKey")},
			"thoth_fleet":            {Tok: makeResource("fleet", "Fleet")},
			"thoth_endpoint":         {Tok: makeResource("fleet", "Endpoint")},
			"thoth_mdm_provider":     {Tok: makeResource("mdm", "Provider")},
			"thoth_mdm_sync":         {Tok: makeResource("mdm", "Sync")},
			"thoth_mcp_vendor":       {Tok: makeResource("mcp", "Vendor")},
			"thoth_mcp_catalog_verify": {
				Tok: makeResource("mcp", "CatalogVerify"),
			},
			"thoth_browser_provider": {Tok: makeResource("browser", "Provider")},
			"thoth_browser_policy":   {Tok: makeResource("browser", "Policy")},
			"thoth_browser_enrollment": {
				Tok: makeResource("browser", "Enrollment"),
			},
		},
		DataSources: map[string]*tfbridge.DataSourceInfo{
			"thoth_approvals": {Tok: makeDataSource("governance", "getApprovals")},
			"thoth_decisions": {Tok: makeDataSource("governance", "getDecisions")},
			"thoth_api_key_authorization": {
				Tok: makeDataSource("access", "getApiKeyAuthorization"),
			},
			"thoth_api_keys": {
				Tok: makeDataSource("access", "getApiKeys"),
			},
			"thoth_billing_pricing": {
				Tok: makeDataSource("billing", "getPricing"),
			},
			"thoth_billing_monthly_cost": {
				Tok: makeDataSource("billing", "getMonthlyCost"),
			},
			"thoth_billing_credit_bank": {
				Tok: makeDataSource("billing", "getCreditBank"),
			},
			"thoth_billing_estimate": {
				Tok: makeDataSource("billing", "getEstimate"),
			},
			"thoth_billing_invoices": {
				Tok: makeDataSource("billing", "getInvoices"),
			},
			"thoth_billing_artifacts": {
				Tok: makeDataSource("billing", "getArtifacts"),
			},
			"thoth_billing_artifact": {
				Tok: makeDataSource("billing", "getArtifact"),
			},
			"thoth_billing_reports": {
				Tok: makeDataSource("billing", "getReports"),
			},
			"thoth_billing_report": {
				Tok: makeDataSource("billing", "getReport"),
			},
			"thoth_evidence_chain": {
				Tok: makeDataSource("governance", "getEvidenceChain"),
			},
			"thoth_evidence_verify": {
				Tok: makeDataSource("governance", "getEvidenceVerify"),
			},
			"thoth_evidence_bundle": {
				Tok: makeDataSource("governance", "getEvidenceBundle"),
			},
			"thoth_evidence_packs": {
				Tok: makeDataSource("governance", "getEvidencePacks"),
			},
			"thoth_agent_observe_summary": {
				Tok: makeDataSource("governance", "getAgentObserveSummary"),
			},
			"thoth_agent_baseline": {
				Tok: makeDataSource("governance", "getAgentBaseline"),
			},
			"thoth_tool_class_recommendations": {
				Tok: makeDataSource("governance", "getToolClassRecommendations"),
			},
			"thoth_proposals": {
				Tok: makeDataSource("governance", "getProposals"),
			},
			"thoth_org_floor": {
				Tok: makeDataSource("governance", "getOrgFloor"),
			},
			"thoth_org_limits": {
				Tok: makeDataSource("governance", "getOrgLimits"),
			},
			"thoth_policy_arming_tools": {
				Tok: makeDataSource("governance", "getPolicyArmingTools"),
			},
			"thoth_scoped_exceptions": {
				Tok: makeDataSource("governance", "getScopedExceptions"),
			},
			"thoth_effective_settings": {
				Tok: makeDataSource("governance", "getEffectiveSettings"),
			},
			"thoth_tool_inventory": {
				Tok: makeDataSource("governance", "getToolInventory"),
			},
			"thoth_session_forensics": {
				Tok: makeDataSource("governance", "getSessionForensics"),
			},
			"thoth_incident_forensics": {
				Tok: makeDataSource("governance", "getIncidentForensics"),
			},
			"thoth_agent_latest_forensics": {
				Tok: makeDataSource("governance", "getAgentLatestForensics"),
			},
			"thoth_endpoints":       {Tok: makeDataSource("fleet", "getEndpoints")},
			"thoth_endpoint_stats":  {Tok: makeDataSource("fleet", "getEndpointStats")},
			"thoth_fleets":          {Tok: makeDataSource("fleet", "getFleets")},
			"thoth_fleet":           {Tok: makeDataSource("fleet", "getFleet")},
			"thoth_tenant_settings": {Tok: makeDataSource("governance", "getTenantSettings")},
			"thoth_governance_feed": {Tok: makeDataSource("governance", "getFeed")},
			"thoth_governance_packs": {
				Tok: makeDataSource("governance", "getPacks"),
			},
			"thoth_governance_pack_rules": {
				Tok: makeDataSource("governance", "getPackRules"),
			},
			"thoth_governance_pack_rule_versions": {
				Tok: makeDataSource("governance", "getPackRuleVersions"),
			},
			"thoth_governance_runtime_status": {
				Tok: makeDataSource("governance", "getRuntimeStatus"),
			},
			"thoth_governance_day7_report": {
				Tok: makeDataSource("governance", "getDay7Report"),
			},
			"thoth_governance_reports_overview": {
				Tok: makeDataSource("governance", "getReportsOverview"),
			},
			"thoth_governance_cost_report": {
				Tok: makeDataSource("governance", "getCostReport"),
			},
			"thoth_governance_executive_summary": {
				Tok: makeDataSource("governance", "getExecutiveSummary"),
			},
			"thoth_governance_board_incident_summary": {
				Tok: makeDataSource("governance", "getBoardIncidentSummary"),
			},
			"thoth_report_data": {
				Tok: makeDataSource("governance", "getReportData"),
			},
			"thoth_policy_bundles": {
				Tok: makeDataSource("governance", "getPolicyBundles"),
			},
			"thoth_effective_policy_bundles": {
				Tok: makeDataSource("governance", "getEffectivePolicyBundles"),
			},
			"thoth_governance_tools": {
				Tok: makeDataSource("governance", "getTools"),
			},
			"thoth_governance_evidence_slos": {
				Tok: makeDataSource("governance", "getEvidenceSlos"),
			},
			"thoth_policy_exception": {
				Tok: makeDataSource("governance", "getPolicyException"),
			},
			"thoth_model_artifacts": {
				Tok: makeDataSource("governance", "getModelArtifacts"),
			},
			"thoth_policy_exceptions": {
				Tok: makeDataSource("governance", "getPolicyExceptions"),
			},
			"thoth_policy_change_artifact": {
				Tok: makeDataSource("governance", "getPolicyChangeArtifact"),
			},
			"thoth_policy_change_artifacts": {
				Tok: makeDataSource("governance", "getPolicyChangeArtifacts"),
			},
			"thoth_api_key_metrics": {Tok: makeDataSource("access", "getApiKeyMetrics")},
			"thoth_mdm_providers":   {Tok: makeDataSource("mdm", "getProviders")},
			"thoth_mdm_sync_job":    {Tok: makeDataSource("mdm", "getSyncJob")},
			"thoth_browser_providers": {
				Tok: makeDataSource("browser", "getProviders"),
			},
			"thoth_browser_policies": {
				Tok: makeDataSource("browser", "getPolicies"),
			},
			"thoth_browser_enrollments": {
				Tok: makeDataSource("browser", "getEnrollments"),
			},
			"thoth_mcp_vendors": {
				Tok: makeDataSource("mcp", "getVendors"),
			},
			"thoth_mcp_vendor": {
				Tok: makeDataSource("mcp", "getVendor"),
			},
			"thoth_mcp_inventory_report": {
				Tok: makeDataSource("mcp", "getInventoryReport"),
			},
			"thoth_mcp_inventory_digest": {
				Tok: makeDataSource("mcp", "getInventoryDigest"),
			},
		},
		JavaScript: &tfbridge.JavaScriptInfo{
			PackageName: "@atensec/pulumi-thoth",
		},
		Python: &tfbridge.PythonInfo{
			PackageName: "pulumi_thoth",
			Requires: map[string]string{
				"pulumi": ">=3.0.0,<4.0.0",
			},
		},
		CSharp: &tfbridge.CSharpInfo{
			RootNamespace: "AtenSecurity.Pulumi",
			PackageReferences: map[string]string{
				"Pulumi": "3.*",
			},
		},
		MetadataInfo: tfbridge.NewProviderMetadata([]byte("{}")),
	}
}

// PluginDownloadURL returns the default GitHub release URL for plugin downloads.
func PluginDownloadURL() string {
	return fmt.Sprintf("github://api.github.com/atensecurity/pulumi-%s", mainPkg)
}

func PackageName() tokens.Package {
	return tokens.Package(mainPkg)
}

func ModuleName() tokens.ModuleName {
	return tokens.ModuleName(mainPkg)
}

func Member(mod string, mem string) tokens.ModuleMember {
	return makeMember(mod, mem)
}

func Type(mod string, typ string) tokens.Type {
	return makeType(mod, typ)
}
