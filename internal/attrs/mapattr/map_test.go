package mapattr_test

import (
	"context"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/attrs/mapattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type secretModel struct {
	Name   types.String `tfsdk:"name"`
	Secret types.String `tfsdk:"secret"`
}

func (m *secretModel) Values(*helpers.Handler) map[string]any { return nil }

func (m *secretModel) SetValues(_ *helpers.Handler, data map[string]any) {
	name, _ := data["name"].(string)
	m.Name = types.StringValue(name)
}

func TestSetKeepsFieldsTheServerDoesNotReturn(t *testing.T) {
	h := helpers.NewHandler(context.Background(), &diag.Diagnostics{})
	value := mapattr.Value(map[string]*secretModel{"a": {Name: types.StringValue("old"), Secret: types.StringValue("s")}})

	mapattr.Set(&value, map[string]any{"m": map[string]any{"a": map[string]any{"name": "new"}}}, "m", h)

	elems, diags := value.ToMap(context.Background())
	if diags.HasError() || elems["a"].Name.ValueString() != "new" || elems["a"].Secret.ValueString() != "s" {
		t.Errorf("expected the name to update and the secret to stay, got %v %v", value, diags)
	}
}
