package inboundapp

import (
	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/objattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

var IDJAGTargetClientValidator = objattr.NewValidator[IDJAGTargetClientModel]("must set target_client_id, continuation, or both")

var IDJAGTargetClientAttributes = map[string]schema.Attribute{
	"target_client_id": stringattr.Default("", stringvalidator.LengthAtMost(254)),
	"continuation":     boolattr.Default(false),
}

type IDJAGTargetClientModel struct {
	TargetClientID stringattr.Type `tfsdk:"target_client_id"`
	Continuation   boolattr.Type   `tfsdk:"continuation"`
}

func (m *IDJAGTargetClientModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	stringattr.Get(m.TargetClientID, data, "targetClientId")
	boolattr.Get(m.Continuation, data, "continuation")
	return data
}

func (m *IDJAGTargetClientModel) SetValues(h *helpers.Handler, data map[string]any) {
	// The backend omits zero values, so a missing field must overwrite the current one or console changes go unnoticed
	targetClientID, _ := data["targetClientId"].(string)
	continuation, _ := data["continuation"].(bool)
	m.TargetClientID = stringattr.Value(targetClientID)
	m.Continuation = boolattr.Value(continuation)
}

func (m *IDJAGTargetClientModel) Validate(h *helpers.Handler) {
	if helpers.HasUnknownValues(m.TargetClientID, m.Continuation) {
		return
	}
	if m.TargetClientID.ValueString() == "" && !m.Continuation.ValueBool() {
		h.Missing("Each id_jag_target_clients entry must set target_client_id or continuation")
	}
}
