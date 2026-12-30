package strsetattr_test

import (
	"context"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/attrs/strsetattr"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/defaults"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultWithValues(t *testing.T) {
	attr := strsetattr.Default([]string{"a", "b"}, stringvalidator.OneOf("a", "b", "c"))
	assert.True(t, attr.Optional)
	assert.True(t, attr.Computed)
	assert.Len(t, attr.Validators, 1)

	require.NotNil(t, attr.Default)
	resp := &defaults.SetResponse{}
	attr.Default.DefaultSet(context.Background(), defaults.SetRequest{}, resp)
	require.False(t, resp.Diagnostics.HasError())
	assert.True(t, strsetattr.Value([]string{"a", "b"}).SetValue.Equal(resp.PlanValue))
}

func TestDefaultEmpty(t *testing.T) {
	attr := strsetattr.Default(stringvalidator.OneOf("a"))
	resp := &defaults.SetResponse{}
	attr.Default.DefaultSet(context.Background(), defaults.SetRequest{}, resp)
	assert.True(t, strsetattr.Empty().SetValue.Equal(resp.PlanValue))
	assert.Equal(t, 0, len(resp.PlanValue.Elements()))
}

func TestGenerated(t *testing.T) {
	attr := strsetattr.Generated()
	assert.True(t, attr.Computed)
	assert.False(t, attr.Optional)
	assert.False(t, attr.Required)
	assert.Nil(t, attr.Default)
	assert.Len(t, attr.PlanModifiers, 1)
}
