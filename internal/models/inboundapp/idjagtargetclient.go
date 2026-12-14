package inboundapp

import (
	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

var IDJAGTargetClientAttributes = map[string]schema.Attribute{
	"target_client_id": stringattr.Default(""),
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
	stringattr.SetDefault(&m.TargetClientID, data, "targetClientId", "")
	boolattr.SetDefault(&m.Continuation, data, "continuation", false)
}
