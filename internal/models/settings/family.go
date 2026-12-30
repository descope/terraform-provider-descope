package settings

import (
	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/intattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

var FamilySettingsSchema = schema.Schema{
	MarkdownDescription: "Manages the project's family account settings. This is a singleton resource, and its id is always the project ID.",
	Attributes:          FamilySettingsAttributes,
}

var FamilySettingsAttributes = map[string]schema.Attribute{
	"id":                            stringattr.Identifier(),
	"project_id":                    stringattr.Required(stringplanmodifier.RequiresReplace()),
	"enabled":                       boolattr.Default(false),
	"max_family_members":            intattr.Default(10),
	"allow_multiple_families_users": boolattr.Default(false),
}

type FamilySettingsModel struct {
	ID                         stringattr.Type `tfsdk:"id"`
	ProjectID                  stringattr.Type `tfsdk:"project_id"`
	Enabled                    boolattr.Type   `tfsdk:"enabled"`
	MaxFamilyMembers           intattr.Type    `tfsdk:"max_family_members"`
	AllowMultipleFamiliesUsers boolattr.Type   `tfsdk:"allow_multiple_families_users"`
}

func (m *FamilySettingsModel) Values(_ *helpers.Handler) map[string]any {
	data := map[string]any{}
	boolattr.Get(m.Enabled, data, "enabled")
	intattr.Get(m.MaxFamilyMembers, data, "maxFamilyMembers")
	boolattr.Get(m.AllowMultipleFamiliesUsers, data, "allowMultipleFamiliesUsers")
	return data
}

func (m *FamilySettingsModel) SetValues(_ *helpers.Handler, data map[string]any) {
	boolattr.Set(&m.Enabled, data, "enabled")
	intattr.Set(&m.MaxFamilyMembers, data, "maxFamilyMembers")
	boolattr.Set(&m.AllowMultipleFamiliesUsers, data, "allowMultipleFamiliesUsers")
}

func (m *FamilySettingsModel) GetID() stringattr.Type        { return m.ID }
func (m *FamilySettingsModel) SetID(id stringattr.Type)      { m.ID = id }
func (m *FamilySettingsModel) GetProjectID() stringattr.Type { return m.ProjectID }
