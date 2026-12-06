package settings

import (
	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

// descope_push_settings is the project-level push authentication settings singleton (id = project_id).

var PushSettingsSchema = schema.Schema{
	MarkdownDescription: "Manages the project-level push authentication settings. This is a singleton resource, and its id is always the project ID.",
	Attributes:          PushSettingsAttributes,
}

var PushSettingsAttributes = map[string]schema.Attribute{
	"id":         stringattr.Identifier(),
	"project_id": stringattr.Required(stringplanmodifier.RequiresReplace()),
	"disabled":   boolattr.Default(false),
}

type PushSettingsModel struct {
	ID        stringattr.Type `tfsdk:"id"`
	ProjectID stringattr.Type `tfsdk:"project_id"`
	Disabled  boolattr.Type   `tfsdk:"disabled"`
}

func (m *PushSettingsModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	boolattr.GetNot(m.Disabled, data, "enabled")
	return data
}

func (m *PushSettingsModel) SetValues(h *helpers.Handler, data map[string]any) {
	boolattr.SetNot(&m.Disabled, data, "enabled")
}

func (m *PushSettingsModel) GetID() stringattr.Type        { return m.ID }
func (m *PushSettingsModel) SetID(id stringattr.Type)      { m.ID = id }
func (m *PushSettingsModel) GetProjectID() stringattr.Type { return m.ProjectID }
