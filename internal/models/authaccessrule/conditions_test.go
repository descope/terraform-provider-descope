package authaccessrule_test

import (
	"context"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/descope/terraform-provider-descope/internal/models/authaccessrule"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func nullRuleModel(t *testing.T) *authaccessrule.AuthAccessRuleModel {
	ctx := context.Background()
	objType, ok := authaccessrule.Schema.Type().TerraformType(ctx).(tftypes.Object)
	require.True(t, ok)
	values := map[string]tftypes.Value{}
	for name, typ := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(typ, nil)
	}
	m := &authaccessrule.AuthAccessRuleModel{}
	diags := (tfsdk.State{Schema: authaccessrule.Schema, Raw: tftypes.NewValue(objType, values)}).Get(ctx, m)
	require.False(t, diags.HasError(), "%v", diags)
	return m
}

func TestAuthAccessRuleConditionsList(t *testing.T) {
	var diags diag.Diagnostics
	h := helpers.NewHandler(context.Background(), &diags)
	m := nullRuleModel(t)

	m.SetValues(h, map[string]any{
		"createdTime":    float64(1700000000),
		"conditionsList": map[string]any{"items": []any{map[string]any{"key": "request.country", "operator": "in", "values": []any{"US", "IL"}}}},
	})
	require.False(t, diags.HasError(), "%v", diags)
	assert.Equal(t, int64(1700000000), m.CreatedTime.ValueInt64())

	data := m.Values(h)
	assert.NotContains(t, data, "conditions")
	assert.NotContains(t, data, "createdTime")
	list, ok := data["conditionsList"].(map[string]any)
	require.True(t, ok)
	items, ok := list["items"].([]any)
	require.True(t, ok)
	require.Len(t, items, 1)
	item, ok := items[0].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "request.country", item["key"])
	assert.Equal(t, "in", item["operator"])
	assert.Equal(t, []string{"US", "IL"}, item["values"])

	m.SetValues(h, map[string]any{})
	assert.Equal(t, map[string]any{"items": []any{}}, m.Values(h)["conditionsList"])
	assert.Equal(t, int64(1700000000), m.CreatedTime.ValueInt64())
	require.False(t, diags.HasError(), "%v", diags)
}
