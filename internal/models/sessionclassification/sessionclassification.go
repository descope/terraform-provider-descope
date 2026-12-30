package sessionclassification

import (
	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/intattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

var Schema = schema.Schema{
	MarkdownDescription: "Manages a session classification in a Descope project, a named set of session rules applied to the users assigned to it. Destroying it leaves those users without a classification, so they go back to the project's session limits and lose any access it gave them to all tenants.",
	Attributes:          SessionClassificationAttributes,
}

var SessionClassificationAttributes = map[string]schema.Attribute{
	"id":                      stringattr.Identifier(),
	"project_id":              stringattr.Required(stringplanmodifier.RequiresReplace()),
	"name":                    stringattr.Required(stringplanmodifier.RequiresReplace()),
	"description":             stringattr.Default(""),
	"session_time_limit_rule": stringattr.Default("SESSION_TIME_LIMIT_RULE_UNSPECIFIED"),
	"access_all_tenants":      boolattr.Default(false),
	"max_concurrent_sessions": intattr.Default(0),
	"created_time":            intattr.Generated(),
}

type SessionClassificationModel struct {
	ID                    stringattr.Type `tfsdk:"id"`
	ProjectID             stringattr.Type `tfsdk:"project_id"`
	Name                  stringattr.Type `tfsdk:"name"`
	Description           stringattr.Type `tfsdk:"description"`
	SessionTimeLimitRule  stringattr.Type `tfsdk:"session_time_limit_rule"`
	AccessAllTenants      boolattr.Type   `tfsdk:"access_all_tenants"`
	MaxConcurrentSessions intattr.Type    `tfsdk:"max_concurrent_sessions"`
	CreatedTime           intattr.Type    `tfsdk:"created_time"`
}

func (m *SessionClassificationModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	stringattr.Get(m.Name, data, "name")
	stringattr.Get(m.Description, data, "description")
	stringattr.Get(m.SessionTimeLimitRule, data, "sessionTimeLimitRule")
	boolattr.Get(m.AccessAllTenants, data, "accessAllTenants")
	intattr.Get(m.MaxConcurrentSessions, data, "maxConcurrentSessions")
	return data
}

func (m *SessionClassificationModel) SetValues(h *helpers.Handler, data map[string]any) {
	stringattr.Set(&m.Name, data, "name")
	stringattr.Set(&m.Description, data, "description")
	stringattr.SetDefault(&m.SessionTimeLimitRule, data, "sessionTimeLimitRule", "SESSION_TIME_LIMIT_RULE_UNSPECIFIED")
	boolattr.Set(&m.AccessAllTenants, data, "accessAllTenants")
	intattr.Set(&m.MaxConcurrentSessions, data, "maxConcurrentSessions")
	intattr.Set(&m.CreatedTime, data, "createdTime")
}

func (m *SessionClassificationModel) GetID() stringattr.Type        { return m.ID }
func (m *SessionClassificationModel) SetID(id stringattr.Type)      { m.ID = id }
func (m *SessionClassificationModel) GetProjectID() stringattr.Type { return m.ProjectID }
