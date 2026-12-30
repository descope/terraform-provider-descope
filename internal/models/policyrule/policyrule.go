package policyrule

import (
	"encoding/json"
	"slices"

	"github.com/descope/terraform-provider-descope/internal/attrs"
	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/intattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/jsonattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/listattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/objattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strsetattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

var Schema = schema.Schema{
	MarkdownDescription: "Manages a single policy rule of the project, which permits or forbids requests for access to its Resources. Rules are evaluated in the order set by the `descope_policy_rule_settings` resource, and the first rule that matches a request decides it. When the project has no default action yet, creating a rule also sets one, even if the rule is disabled: usually `block` when the project's oldest rule is a `permit`, or `allow` when it is a `forbid`. Set `default_action` in `descope_policy_rule_settings` to choose it.",
	Attributes:          PolicyRuleAttributes,
}

var PolicyRuleAttributes = map[string]schema.Attribute{
	"id":               stringattr.Identifier(),
	"project_id":       stringattr.Required(stringplanmodifier.RequiresReplace()),
	"name":             stringattr.Required(),
	"description":      stringattr.Default(""),
	"enabled":          boolattr.Default(false),
	"rule_family":      stringattr.Required(),
	"action_kinds":     strsetattr.Required(setvalidator.SizeAtLeast(1)),
	"effect":           stringattr.Required(),
	"principal_type":   stringattr.Required(),
	"principal_ids":    strsetattr.Default(),
	"resource_targets": listattr.Required[PolicyRuleResourceTargetModel](PolicyRuleResourceTargetAttributes, listvalidator.SizeAtLeast(1)),
	"grants":           listattr.Default[PolicyRuleGrantModel](PolicyRuleGrantAttributes),
	"conditions":       listattr.Default[PolicyRuleConditionModel](PolicyRuleConditionAttributes, PolicyRuleConditionValidator),
	"expire_time":      intattr.Default(0),
	"created_time":     intattr.Generated(),
}

type PolicyRuleModel struct {
	ID              stringattr.Type                              `tfsdk:"id"`
	ProjectID       stringattr.Type                              `tfsdk:"project_id"`
	Name            stringattr.Type                              `tfsdk:"name"`
	Description     stringattr.Type                              `tfsdk:"description"`
	Enabled         boolattr.Type                                `tfsdk:"enabled"`
	RuleFamily      stringattr.Type                              `tfsdk:"rule_family"`
	ActionKinds     strsetattr.Type                              `tfsdk:"action_kinds"`
	Effect          stringattr.Type                              `tfsdk:"effect"`
	PrincipalType   stringattr.Type                              `tfsdk:"principal_type"`
	PrincipalIDs    strsetattr.Type                              `tfsdk:"principal_ids"`
	ResourceTargets listattr.Type[PolicyRuleResourceTargetModel] `tfsdk:"resource_targets"`
	Grants          listattr.Type[PolicyRuleGrantModel]          `tfsdk:"grants"`
	Conditions      listattr.Type[PolicyRuleConditionModel]      `tfsdk:"conditions"`
	ExpireTime      intattr.Type                                 `tfsdk:"expire_time"`
	CreatedTime     intattr.Type                                 `tfsdk:"created_time"`
}

func (m *PolicyRuleModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	stringattr.Get(m.Name, data, "name")
	stringattr.Get(m.Description, data, "description")
	boolattr.Get(m.Enabled, data, "enabled")
	stringattr.Get(m.RuleFamily, data, "ruleFamily")
	strsetattr.Get(m.ActionKinds, data, "actionKinds", h)
	stringattr.Get(m.Effect, data, "effect")
	stringattr.Get(m.PrincipalType, data, "principalType")
	strsetattr.Get(m.PrincipalIDs, data, "principalSelector", h)
	listattr.Get(m.ResourceTargets, data, "resourceTargets", h)
	listattr.Get(m.Grants, data, "grants", h)
	listattr.Get(m.Conditions, data, "conditions", h)
	intattr.Get(m.ExpireTime, data, "expireTime")
	return data
}

func (m *PolicyRuleModel) SetValues(h *helpers.Handler, data map[string]any) {
	stringattr.Set(&m.Name, data, "name")
	stringattr.Set(&m.Description, data, "description")
	boolattr.Set(&m.Enabled, data, "enabled")
	stringattr.Set(&m.RuleFamily, data, "ruleFamily")
	setUniqueStrings(&m.ActionKinds, data, "actionKinds", h)
	stringattr.Set(&m.Effect, data, "effect")
	stringattr.Set(&m.PrincipalType, data, "principalType")
	setUniqueStrings(&m.PrincipalIDs, data, "principalSelector", h)
	listattr.Set(&m.ResourceTargets, data, "resourceTargets", h)
	listattr.Set(&m.Grants, data, "grants", h)
	listattr.Set(&m.Conditions, data, "conditions", h)
	intattr.Set(&m.ExpireTime, data, "expireTime")
	intattr.Set(&m.CreatedTime, data, "createdTime")
}

func (m *PolicyRuleModel) GetID() stringattr.Type {
	return m.ID
}

func (m *PolicyRuleModel) SetID(id stringattr.Type) {
	m.ID = id
}

func (m *PolicyRuleModel) GetProjectID() stringattr.Type {
	return m.ProjectID
}

// PolicyRuleResourceTarget

var PolicyRuleResourceTargetAttributes = map[string]schema.Attribute{
	"type":        stringattr.Required(),
	"all_of_type": boolattr.Default(false),
	"ids":         strsetattr.Default(),
}

type PolicyRuleResourceTargetModel struct {
	Type      stringattr.Type `tfsdk:"type"`
	AllOfType boolattr.Type   `tfsdk:"all_of_type"`
	IDs       strsetattr.Type `tfsdk:"ids"`
}

func (m *PolicyRuleResourceTargetModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	stringattr.Get(m.Type, data, "type")
	boolattr.Get(m.AllOfType, data, "allOfType")
	strsetattr.Get(m.IDs, data, "ids", h)
	return data
}

func (m *PolicyRuleResourceTargetModel) SetValues(h *helpers.Handler, data map[string]any) {
	stringattr.Set(&m.Type, data, "type")
	boolattr.Set(&m.AllOfType, data, "allOfType")
	setUniqueStrings(&m.IDs, data, "ids", h)
}

// PolicyRuleGrant

var PolicyRuleGrantAttributes = map[string]schema.Attribute{
	"scopes":            strsetattr.Default(),
	"allowed_audiences": strsetattr.Default(),
	"all_scopes":        boolattr.Default(false),
}

type PolicyRuleGrantModel struct {
	Scopes           strsetattr.Type `tfsdk:"scopes"`
	AllowedAudiences strsetattr.Type `tfsdk:"allowed_audiences"`
	AllScopes        boolattr.Type   `tfsdk:"all_scopes"`
}

func (m *PolicyRuleGrantModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	strsetattr.Get(m.Scopes, data, "scopes", h)
	strsetattr.Get(m.AllowedAudiences, data, "allowedAudiences", h)
	boolattr.Get(m.AllScopes, data, "allScopes")
	return data
}

func (m *PolicyRuleGrantModel) SetValues(h *helpers.Handler, data map[string]any) {
	setUniqueStrings(&m.Scopes, data, "scopes", h)
	setUniqueStrings(&m.AllowedAudiences, data, "allowedAudiences", h)
	boolattr.Set(&m.AllScopes, data, "allScopes")
}

// PolicyRuleCondition

var PolicyRuleConditionValidator = objattr.NewValidator[PolicyRuleConditionModel]("must have a valid JSON value")

var PolicyRuleConditionAttributes = map[string]schema.Attribute{
	"key":      stringattr.Required(),
	"operator": stringattr.Required(),
	"value":    stringattr.Required(jsonattr.UseStateWhenEquivalent()),
}

type PolicyRuleConditionModel struct {
	Key      stringattr.Type `tfsdk:"key"`
	Operator stringattr.Type `tfsdk:"operator"`
	Value    jsonattr.Type   `tfsdk:"value"`
}

func (m *PolicyRuleConditionModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	stringattr.Get(m.Key, data, "key")
	stringattr.Get(m.Operator, data, "operator")
	if m.validateValue(h) {
		jsonattr.Get(m.Value, data, "value")
	}
	return data
}

func (m *PolicyRuleConditionModel) SetValues(h *helpers.Handler, data map[string]any) {
	stringattr.Set(&m.Key, data, "key")
	stringattr.Set(&m.Operator, data, "operator")
	jsonattr.Set(&m.Value, data, "value")
}

func (m *PolicyRuleConditionModel) Validate(h *helpers.Handler) {
	if helpers.HasUnknownValues(m.Value) {
		return
	}
	m.validateValue(h)
}

func (m *PolicyRuleConditionModel) validateValue(h *helpers.Handler) bool {
	if !json.Valid([]byte(m.Value.ValueString())) {
		h.Invalid("The value of the %s condition must be a JSON document, e.g., jsonencode(\"example\")", m.Key.ValueString())
		return false
	}
	return true
}

// Utils

func setUniqueStrings(s *strsetattr.Type, data map[string]any, key string, h *helpers.Handler) {
	values := slices.Compact(slices.Sorted(slices.Values(attrs.GetStringSlice(data, key))))
	unique := make([]any, len(values))
	for i, value := range values {
		unique[i] = value
	}
	strsetattr.Set(s, map[string]any{key: unique}, key, h)
}
