package inboundapp

import (
	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/intattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/objattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strsetattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var TokenHookSettingsValidator = objattr.NewValidator[TokenHookSettingsModel]("must name the grants for a flow, and nothing else without one")

var TokenHookSettingsAttributes = map[string]schema.Attribute{
	"flow_id":    schema.StringAttribute{Required: true},
	"grants":     strsetattr.Default(stringvalidator.OneOf("client_credentials", "token_exchange", "jwt_bearer", "refresh_token")),
	"timeout_ms": intattr.Default(0, int64validator.Between(0, 5000)),
	"fail_open":  boolattr.Default(false),
}

type TokenHookSettingsModel struct {
	FlowID    stringattr.Type `tfsdk:"flow_id"`
	Grants    strsetattr.Type `tfsdk:"grants"`
	TimeoutMs intattr.Type    `tfsdk:"timeout_ms"`
	FailOpen  boolattr.Type   `tfsdk:"fail_open"`
}

func (m *TokenHookSettingsModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	stringattr.Get(m.FlowID, data, "flowId")
	strsetattr.Get(m.Grants, data, "grants", h)
	intattr.Get(m.TimeoutMs, data, "timeoutMs")
	boolattr.Get(m.FailOpen, data, "failOpen")
	return data
}

func (m *TokenHookSettingsModel) SetValues(h *helpers.Handler, data map[string]any) {
	stringattr.Set(&m.FlowID, data, "flowId")
	strsetattr.Set(&m.Grants, data, "grants", h)
	m.TimeoutMs, m.FailOpen = intattr.Value(0), boolattr.Value(false)
	intattr.Set(&m.TimeoutMs, data, "timeoutMs")
	boolattr.Set(&m.FailOpen, data, "failOpen")
}

func (m *TokenHookSettingsModel) Validate(h *helpers.Handler) {
	if helpers.HasUnknownValues(m.FlowID, m.Grants, m.TimeoutMs, m.FailOpen) {
		return
	}
	if m.FlowID.ValueString() != "" {
		if len(m.Grants.Elements()) == 0 {
			h.Missing("The grants field requires at least one entry when flow_id is set")
		}
	} else if len(m.Grants.Elements()) > 0 || m.TimeoutMs.ValueInt64() != 0 || m.FailOpen.ValueBool() {
		h.Conflict("The grants, timeout_ms and fail_open fields cannot be set when flow_id is empty, which removes the token hook")
	}
}

func isRemovedTokenHook(o objattr.Type[TokenHookSettingsModel], h *helpers.Handler) bool {
	if o.IsNull() || o.IsUnknown() {
		return false
	}
	hook := helpers.Require(o.ToObject(h.Ctx))
	return hook.FlowID.Equal(types.StringValue(""))
}
