package accesskey

import (
	"context"

	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strsetattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
)

const resourceReplacementDescription = "Adding, removing or changing the resource of an access key requires the access key to be replaced."

var resourceReplacement = objectplanmodifier.RequiresReplaceIf(isResourceReplacement, resourceReplacementDescription, resourceReplacementDescription)

var AccessKeyResourceAttributes = map[string]schema.Attribute{
	"id":     stringattr.Required(),
	"scopes": strsetattr.Required(setvalidator.SizeAtLeast(1), stringattr.NonEmptyValidator),
}

type AccessKeyResourceModel struct {
	ID     stringattr.Type `tfsdk:"id"`
	Scopes strsetattr.Type `tfsdk:"scopes"`
}

func (m *AccessKeyResourceModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	stringattr.Get(m.ID, data, "id")
	strsetattr.Get(m.Scopes, data, "scopes", h)
	return data
}

func (m *AccessKeyResourceModel) SetValues(h *helpers.Handler, data map[string]any) {
	stringattr.Set(&m.ID, data, "id")
	strsetattr.Set(&m.Scopes, data, "scopes", h)
}

func isResourceReplacement(_ context.Context, req planmodifier.ObjectRequest, resp *objectplanmodifier.RequiresReplaceIfFuncResponse) {
	if req.PlanValue.IsUnknown() || req.StateValue.IsNull() != req.PlanValue.IsNull() {
		resp.RequiresReplace = true
		return
	}
	if req.PlanValue.IsNull() {
		return
	}
	stateID, planID := req.StateValue.Attributes()["id"], req.PlanValue.Attributes()["id"]
	resp.RequiresReplace = planID == nil || planID.IsUnknown() || !planID.Equal(stateID)
}
