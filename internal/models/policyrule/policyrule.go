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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

var Schema = schema.Schema{
	MarkdownDescription: "Manages a policy rule in a Descope project. Policy rules decide which apps and users can get tokens for which Resources, and with which scopes. Rules are evaluated in order, and the first rule that matches a request decides. The `descope_policy_rule_settings` resource sets what happens to a request that no rule matches.",
	Attributes:          PolicyRuleAttributes,
}

var PolicyRuleAttributes = map[string]schema.Attribute{
	"id":                 stringattr.Identifier(),
	"project_id":         stringattr.Required(stringplanmodifier.RequiresReplace()),
	"name":               stringattr.Required(),
	"description":        stringattr.Default(""),
	"enabled":            boolattr.Default(false),
	"rule_family":        stringattr.Required(),
	"action_kinds":       strsetattr.Required(),
	"effect":             stringattr.Required(),
	"principal_type":     stringattr.Required(),
	"principal_selector": strsetattr.Default(),
	"resource_targets":   listattr.Required[PolicyRuleResourceTargetModel](PolicyRuleResourceTargetAttributes),
	"grants":             listattr.Default[PolicyRuleGrantModel](PolicyRuleGrantAttributes),
	"conditions":         listattr.Default[PolicyRuleConditionModel](PolicyRuleConditionAttributes, PolicyRuleConditionValidator),
	"expire_time":        intattr.Default(0),
	"evaluation_order":   intattr.OptionalRecomputed(),
	"created_time":       intattr.Generated(),
}

type PolicyRuleModel struct {
	ID                stringattr.Type                              `tfsdk:"id"`
	ProjectID         stringattr.Type                              `tfsdk:"project_id"`
	Name              stringattr.Type                              `tfsdk:"name"`
	Description       stringattr.Type                              `tfsdk:"description"`
	Enabled           boolattr.Type                                `tfsdk:"enabled"`
	RuleFamily        stringattr.Type                              `tfsdk:"rule_family"`
	ActionKinds       strsetattr.Type                              `tfsdk:"action_kinds"`
	Effect            stringattr.Type                              `tfsdk:"effect"`
	PrincipalType     stringattr.Type                              `tfsdk:"principal_type"`
	PrincipalSelector strsetattr.Type                              `tfsdk:"principal_selector"`
	ResourceTargets   listattr.Type[PolicyRuleResourceTargetModel] `tfsdk:"resource_targets"`
	Grants            listattr.Type[PolicyRuleGrantModel]          `tfsdk:"grants"`
	Conditions        listattr.Type[PolicyRuleConditionModel]      `tfsdk:"conditions"`
	ExpireTime        intattr.Type                                 `tfsdk:"expire_time"`
	EvaluationOrder   intattr.Type                                 `tfsdk:"evaluation_order"`
	CreatedTime       intattr.Type                                 `tfsdk:"created_time"`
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
	strsetattr.Get(m.PrincipalSelector, data, "principalSelector", h)
	listattr.Get(m.ResourceTargets, data, "resourceTargets", h)
	listattr.Get(m.Grants, data, "grants", h)
	listattr.Get(m.Conditions, data, "conditions", h)
	intattr.Get(m.ExpireTime, data, "expireTime")
	intattr.Get(m.EvaluationOrder, data, "evaluationOrder")
	return data
}

func (m *PolicyRuleModel) SetValues(h *helpers.Handler, data map[string]any) {
	stringattr.Set(&m.Name, data, "name")
	stringattr.SetDefault(&m.Description, data, "description", "")
	boolattr.SetDefault(&m.Enabled, data, "enabled", false)
	stringattr.Set(&m.RuleFamily, data, "ruleFamily")
	setUniqueStrings(&m.ActionKinds, data, "actionKinds")
	stringattr.Set(&m.Effect, data, "effect")
	stringattr.Set(&m.PrincipalType, data, "principalType")
	setUniqueStrings(&m.PrincipalSelector, data, "principalSelector")
	listattr.Set(&m.ResourceTargets, data, "resourceTargets", h)
	listattr.Set(&m.Grants, data, "grants", h)
	listattr.Set(&m.Conditions, data, "conditions", h)
	intattr.SetDefault(&m.ExpireTime, data, "expireTime", 0)
	intattr.Set(&m.EvaluationOrder, data, "evaluationOrder")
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
	boolattr.SetDefault(&m.AllOfType, data, "allOfType", false)
	setUniqueStrings(&m.IDs, data, "ids")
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
	setUniqueStrings(&m.Scopes, data, "scopes")
	setUniqueStrings(&m.AllowedAudiences, data, "allowedAudiences")
	boolattr.SetDefault(&m.AllScopes, data, "allScopes", false)
}

// PolicyRuleCondition

var PolicyRuleConditionValidator = objattr.NewValidator[PolicyRuleConditionModel]("must have a value that is valid JSON")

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
	jsonattr.Get(m.Value, data, "value")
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
	if !json.Valid([]byte(m.Value.ValueString())) {
		h.Invalid("The value attribute of a condition must be valid JSON, so use jsonencode to write it")
	}
}

// Utils

func setUniqueStrings(s *strsetattr.Type, data map[string]any, key string) {
	values := attrs.GetStringSlice(data, key)
	slices.Sort(values)
	*s = strsetattr.Value(slices.Compact(values))
}
