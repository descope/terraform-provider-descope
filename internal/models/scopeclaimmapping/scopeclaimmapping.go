package scopeclaimmapping

import (
	"maps"
	"slices"

	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/listattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/setattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strmapattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strsetattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

var Schema = schema.Schema{
	MarkdownDescription: "Manages the project-wide mapping of OIDC scopes to the claims they add to tokens. This is a singleton resource, and its id is always the project ID. Declare only one per project. Applying it replaces any mapping the project already has, and destroying it removes the mapping. Applications that take a scope's claims from this mapping stop getting them when its entry is removed. Descope can add entries for the `profile` and `email` scopes once, when the project gets its first OIDC application, inbound application created outside Terraform, or MCP server, even if this resource already set the mapping. The next plan then shows them as a change, and applying it removes them. A scope that the mapping already has is left alone, so define `profile` and `email` in `mappings` to keep these entries or to avoid the change.",
	Attributes:          ProjectScopeClaimMappingAttributes,
}

var ProjectScopeClaimMappingAttributes = map[string]schema.Attribute{
	"id":         stringattr.Identifier(),
	"project_id": stringattr.Required(stringplanmodifier.RequiresReplace()),
	"mappings":   listattr.Default[ProjectScopeClaimEntryModel](ProjectScopeClaimEntryAttributes),
}

type ProjectScopeClaimMappingModel struct {
	ID        stringattr.Type                            `tfsdk:"id"`
	ProjectID stringattr.Type                            `tfsdk:"project_id"`
	Mappings  listattr.Type[ProjectScopeClaimEntryModel] `tfsdk:"mappings"`
}

func (m *ProjectScopeClaimMappingModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	listattr.Get(m.Mappings, data, "mappings", h)
	return data
}

func (m *ProjectScopeClaimMappingModel) SetValues(h *helpers.Handler, data map[string]any) {
	listattr.Set(&m.Mappings, data, "mappings", h)
}

func (m *ProjectScopeClaimMappingModel) Validate(h *helpers.Handler) {
	for entry := range listattr.Iterator(m.Mappings, h) {
		seen := map[string]bool{}
		for target := range setattr.Iterator(entry.ClaimTargets, h) {
			if helpers.HasUnknownValues(target.Claim) {
				continue
			}
			claim := target.Claim.ValueString()
			if seen[claim] {
				h.Invalid("The claim_targets attribute must not list the %q claim more than once", claim)
			}
			seen[claim] = true
		}
	}
}

func (m *ProjectScopeClaimMappingModel) GetID() stringattr.Type        { return m.ID }
func (m *ProjectScopeClaimMappingModel) SetID(id stringattr.Type)      { m.ID = id }
func (m *ProjectScopeClaimMappingModel) GetProjectID() stringattr.Type { return m.ProjectID }

var ProjectScopeClaimEntryAttributes = map[string]schema.Attribute{
	"scope":                   stringattr.Required(),
	"claims":                  strmapattr.Default(),
	"description":             stringattr.Default(""),
	"claim_targets":           setattr.Default[ProjectScopeClaimTargetModel](ProjectScopeClaimTargetAttributes),
	"add_to_new_applications": boolattr.Default(false),
}

type ProjectScopeClaimEntryModel struct {
	Scope                stringattr.Type                            `tfsdk:"scope"`
	Claims               strmapattr.Type                            `tfsdk:"claims"`
	Description          stringattr.Type                            `tfsdk:"description"`
	ClaimTargets         setattr.Type[ProjectScopeClaimTargetModel] `tfsdk:"claim_targets"`
	AddToNewApplications boolattr.Type                              `tfsdk:"add_to_new_applications"`
}

func (m *ProjectScopeClaimEntryModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	stringattr.Get(m.Scope, data, "scope")
	strmapattr.Get(m.Claims, data, "claims", h)
	stringattr.Get(m.Description, data, "description")
	getClaimTargets(m.ClaimTargets, data, "claimTargets", h)
	boolattr.Get(m.AddToNewApplications, data, "addToNewApplications")
	return data
}

func (m *ProjectScopeClaimEntryModel) SetValues(h *helpers.Handler, data map[string]any) {
	stringattr.Set(&m.Scope, data, "scope")
	strmapattr.Set(&m.Claims, data, "claims", h)
	stringattr.SetDefault(&m.Description, data, "description", "")
	setClaimTargets(&m.ClaimTargets, data, "claimTargets", h)
	boolattr.SetDefault(&m.AddToNewApplications, data, "addToNewApplications", false)
}

var ProjectScopeClaimTargetAttributes = map[string]schema.Attribute{
	"claim":  stringattr.Required(),
	"tokens": strsetattr.Required(),
}

type ProjectScopeClaimTargetModel struct {
	Claim  stringattr.Type `tfsdk:"claim"`
	Tokens strsetattr.Type `tfsdk:"tokens"`
}

func (m *ProjectScopeClaimTargetModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	strsetattr.Get(m.Tokens, data, "tokens", h)
	return data
}

func (m *ProjectScopeClaimTargetModel) SetValues(h *helpers.Handler, data map[string]any) {
	strsetattr.Set(&m.Tokens, data, "tokens", h)
}

func getClaimTargets(s setattr.Type[ProjectScopeClaimTargetModel], data map[string]any, key string, h *helpers.Handler) {
	if s.IsNull() || s.IsUnknown() {
		return
	}
	targets := map[string]any{}
	for target := range setattr.Iterator(s, h) {
		claim := target.Claim.ValueString()
		if _, ok := targets[claim]; ok {
			h.Invalid("The claim_targets attribute must not list the %q claim more than once", claim)
		}
		targets[claim] = target.Values(h)
	}
	data[key] = targets
}

func setClaimTargets(s *setattr.Type[ProjectScopeClaimTargetModel], data map[string]any, key string, h *helpers.Handler) {
	targets, _ := data[key].(map[string]any)
	elems := []*ProjectScopeClaimTargetModel{}
	for _, claim := range slices.Sorted(maps.Keys(targets)) {
		target := &ProjectScopeClaimTargetModel{Claim: stringattr.Value(claim)}
		values, _ := targets[claim].(map[string]any)
		target.SetValues(h, values)
		elems = append(elems, target)
	}
	claims, _ := data["claims"].(map[string]any)
	for target := range setattr.Iterator(*s, h) {
		claim := target.Claim.ValueString()
		_, returned := targets[claim]
		_, mapped := claims[claim]
		tokensEmpty := !helpers.HasUnknownValues(target.Tokens) && !target.Tokens.IsNull() && len(target.Tokens.Elements()) == 0
		if tokensEmpty && mapped && !returned {
			elems = append(elems, target)
		}
	}
	*s = setattr.Value(elems)
}
