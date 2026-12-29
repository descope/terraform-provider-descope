package datasources

import (
	"testing"

	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/intattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strsetattr"
	"github.com/descope/terraform-provider-descope/internal/models/gateway"
	dsschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/stretchr/testify/require"
)

func TestDataSourceSchema(t *testing.T) {
	converted := toDataSourceSchema(schema.Schema{
		MarkdownDescription: "about",
		Attributes: map[string]schema.Attribute{
			"required": stringattr.Required(stringattr.StandardLenValidator, stringplanmodifier.RequiresReplace()),
			"computed": stringattr.Generated(),
			"secret":   stringattr.SecretGenerated(false),
			"flag":     boolattr.Nullable(),
			"count":    intattr.Required(),
		},
	})
	require.Equal(t, "about", converted.MarkdownDescription)
	require.Len(t, converted.Attributes, 5)

	required, ok := converted.Attributes["required"].(dsschema.StringAttribute)
	require.True(t, ok)
	require.True(t, required.Required)
	require.Len(t, required.Validators, 2)

	require.True(t, converted.Attributes["computed"].IsComputed())
	require.False(t, converted.Attributes["computed"].IsSensitive())
	require.True(t, converted.Attributes["secret"].IsSensitive())
	require.IsType(t, dsschema.BoolAttribute{}, converted.Attributes["flag"])
	require.True(t, converted.Attributes["flag"].IsOptional())
	require.IsType(t, dsschema.Int64Attribute{}, converted.Attributes["count"])
}

func TestDataSourceSchemaRefusesOtherTypes(t *testing.T) {
	require.PanicsWithValue(t, "unsupported data source attribute type for names: schema.SetAttribute", func() {
		toDataSourceSchema(schema.Schema{Attributes: map[string]schema.Attribute{"names": strsetattr.Required()}})
	})
}

func TestDataSourceDocs(t *testing.T) {
	for name, attribute := range toDataSourceSchema(gateway.GatewayConfigSchema).Attributes {
		require.NotEmpty(t, attribute.GetMarkdownDescription(), "expected a description for %s", name)
	}
}
