package settings

import (
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

var PolicyRuleSettingsSchema = schema.Schema{
	MarkdownDescription: "Manages the project-level settings of the `descope_policy_rule` resources: what happens to a request that no rule matches. This is a singleton resource, and its id is always the project ID. Declare only one per project. Removing this resource stops Terraform from managing the settings but leaves them in place, and a project that has a default action can't go back to having none.",
	Attributes:          PolicyRuleSettingsAttributes,
}

var PolicyRuleSettingsAttributes = map[string]schema.Attribute{
	"id":             stringattr.Identifier(),
	"project_id":     stringattr.Required(stringplanmodifier.RequiresReplace()),
	"default_action": stringattr.Required(),
}

type PolicyRuleSettingsModel struct {
	ID            stringattr.Type `tfsdk:"id"`
	ProjectID     stringattr.Type `tfsdk:"project_id"`
	DefaultAction stringattr.Type `tfsdk:"default_action"`
}

func (m *PolicyRuleSettingsModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	stringattr.Get(m.DefaultAction, data, "defaultAction")
	return data
}

func (m *PolicyRuleSettingsModel) SetValues(h *helpers.Handler, data map[string]any) {
	stringattr.SetDefault(&m.DefaultAction, data, "defaultAction", "")
}

func (m *PolicyRuleSettingsModel) GetID() stringattr.Type        { return m.ID }
func (m *PolicyRuleSettingsModel) SetID(id stringattr.Type)      { m.ID = id }
func (m *PolicyRuleSettingsModel) GetProjectID() stringattr.Type { return m.ProjectID }
