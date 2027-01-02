package inboundapp

import (
	"context"

	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/objattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var IDJAGTargetClientValidator = objattr.NewValidator[IDJAGTargetClientModel]("must set target_client_id, continuation, or both")

var IDJAGTargetClientAttributes = map[string]schema.Attribute{
	"target_client_id": schema.StringAttribute{
		Optional:      true,
		Computed:      true,
		Validators:    []validator.String{stringvalidator.LengthAtMost(254)},
		PlanModifiers: []planmodifier.String{entryDefault{}},
	},
	"continuation": schema.BoolAttribute{
		Optional:      true,
		Computed:      true,
		PlanModifiers: []planmodifier.Bool{entryDefault{}},
	},
}

type entryDefault struct{}

func (entryDefault) Description(context.Context) string {
	return "an omitted field of a configured entry takes its default"
}

func (d entryDefault) MarkdownDescription(ctx context.Context) string {
	return d.Description(ctx)
}

func (entryDefault) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.ConfigValue.IsNull() && isEntryConfigured(ctx, req.Config, req.Path, &resp.Diagnostics) {
		resp.PlanValue = types.StringValue("")
	}
}

func (entryDefault) PlanModifyBool(ctx context.Context, req planmodifier.BoolRequest, resp *planmodifier.BoolResponse) {
	if req.ConfigValue.IsNull() && isEntryConfigured(ctx, req.Config, req.Path, &resp.Diagnostics) {
		resp.PlanValue = types.BoolValue(false)
	}
}

func isEntryConfigured(ctx context.Context, config tfsdk.Config, field path.Path, diags *diag.Diagnostics) bool {
	var targets attr.Value
	diags.Append(config.GetAttribute(ctx, field.ParentPath().ParentPath(), &targets)...)
	return !targets.IsNull()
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
