package settings

import (
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strlistattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var PolicyRuleSettingsSchema = schema.Schema{
	MarkdownDescription: "Manages the project's policy rule settings: the evaluation order of its `descope_policy_rule` resources and the action taken when no rule matches. This is a singleton resource, and its id is always the project ID. Declare only one per project. Removing this resource stops Terraform from managing the settings but leaves them in place.",
	Attributes:          PolicyRuleSettingsAttributes,
}

var PolicyRuleSettingsAttributes = map[string]schema.Attribute{
	"id":             stringattr.Identifier(),
	"project_id":     stringattr.Required(stringplanmodifier.RequiresReplace()),
	"default_action": stringattr.Optional(stringattr.NonEmptyValidator),
	"rule_ids":       strlistattr.Default(listvalidator.UniqueValues()),
}

type PolicyRuleSettingsModel struct {
	ID            stringattr.Type  `tfsdk:"id"`
	ProjectID     stringattr.Type  `tfsdk:"project_id"`
	DefaultAction stringattr.Type  `tfsdk:"default_action"`
	RuleIDs       strlistattr.Type `tfsdk:"rule_ids"`
}

func (m *PolicyRuleSettingsModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	stringattr.Get(m.DefaultAction, data, "defaultAction")
	strlistattr.Get(m.RuleIDs, data, "ruleIds", h)
	return data
}

func (m *PolicyRuleSettingsModel) SetValues(h *helpers.Handler, data map[string]any) {
	stringattr.Set(&m.DefaultAction, data, "defaultAction")
	strlistattr.Set(&m.RuleIDs, data, "ruleIds", h)
}

func (m *PolicyRuleSettingsModel) ModifyPlan(_ *helpers.Handler, config *PolicyRuleSettingsModel, state *PolicyRuleSettingsModel) {
	if config.DefaultAction.IsNull() && state.DefaultAction.ValueString() == "" && !m.RuleIDs.Equal(state.RuleIDs) {
		m.DefaultAction = types.StringUnknown()
	}
}

func (m *PolicyRuleSettingsModel) GetID() stringattr.Type        { return m.ID }
func (m *PolicyRuleSettingsModel) SetID(id stringattr.Type)      { m.ID = id }
func (m *PolicyRuleSettingsModel) GetProjectID() stringattr.Type { return m.ProjectID }
