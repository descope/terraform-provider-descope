package settings

import (
	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/durationattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

// descope_notp_settings is the project-level NOTP (WhatsApp) settings singleton (id = project_id).

var NOTPSettingsSchema = schema.Schema{
	MarkdownDescription: "Manages the project-level NOTP (WhatsApp) authentication settings. This is a singleton resource, and its id is always the project ID.",
	Attributes:          NOTPSettingsAttributes,
}

var NOTPSettingsAttributes = map[string]schema.Attribute{
	"id":              stringattr.Identifier(),
	"project_id":      stringattr.Required(stringplanmodifier.RequiresReplace()),
	"disabled":        boolattr.Default(false),
	"expiration_time": durationattr.Default("3 minutes", durationattr.MinimumValue("1 minute")),
}

type NOTPSettingsModel struct {
	ID             stringattr.Type `tfsdk:"id"`
	ProjectID      stringattr.Type `tfsdk:"project_id"`
	Disabled       boolattr.Type   `tfsdk:"disabled"`
	ExpirationTime stringattr.Type `tfsdk:"expiration_time"`
}

func (m *NOTPSettingsModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	boolattr.GetNot(m.Disabled, data, "enabled")
	durationattr.Get(m.ExpirationTime, data, "expirationTime")
	return data
}

func (m *NOTPSettingsModel) SetValues(h *helpers.Handler, data map[string]any) {
	boolattr.SetNot(&m.Disabled, data, "enabled")
	durationattr.SetDefault(&m.ExpirationTime, data, "expirationTime", "3 minutes")
}

func (m *NOTPSettingsModel) GetID() stringattr.Type        { return m.ID }
func (m *NOTPSettingsModel) SetID(id stringattr.Type)      { m.ID = id }
func (m *NOTPSettingsModel) GetProjectID() stringattr.Type { return m.ProjectID }
